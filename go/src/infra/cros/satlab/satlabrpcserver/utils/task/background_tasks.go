// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package task

import (
	"container/heap"
	"context"
	"fmt"
	"os"
	"path"
	"sync"
	"time"

	"github.com/stretchr/testify/mock"
	"go.chromium.org/luci/common/logging"
)

const FilePrefix = "job-logs-"
const Output = "/tmp"

type Task interface {
	ID() string
	Execute(ctx context.Context) error
	Next() Task
	CurrentStatus() TaskStatus

	SetPriority(int)
	Priority() int

	SetIndex(int)
	Index() int

	SetTimeout(time.Duration)
	Timeout() time.Duration
}

type TaskStatus int

const (
	Pending TaskStatus = iota
	Downloading
	Zipping
	Uploading
	Completed
	Failed
)

type Status struct {
	ID        string
	Status    TaskStatus
	Error     error
	Url       string
	CreatedAt time.Time
}

type TaskHeap []Task

func (h TaskHeap) Len() int {
	return len(h)
}

func (h TaskHeap) Less(i, j int) bool {
	return h[i].Priority() < h[j].Priority()
}
func (h TaskHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].SetIndex(i)
	h[j].SetIndex(j)
}

func (h *TaskHeap) Push(t interface{}) {
	*h = append(*h, t.(Task))
	n := len(*h)
	(*h)[n-1].SetIndex(n - 1)
}

func (h *TaskHeap) Pop() interface{} {
	old := *h
	n := len(old)
	job := old[n-1]
	old[n-1] = nil   // Avoid memory leak
	job.SetIndex(-1) // For safety
	*h = old[0 : n-1]
	return job
}

type ThreadSafeTaskHeap struct {
	mu   sync.RWMutex
	heap TaskHeap
}

func NewThreadSafeHeap() *ThreadSafeTaskHeap {
	h := &ThreadSafeTaskHeap{
		heap: make(TaskHeap, 0),
	}
	heap.Init(&h.heap)
	return h
}

func (h *ThreadSafeTaskHeap) Push(task Task) {
	h.mu.Lock()
	defer h.mu.Unlock()
	heap.Push(&h.heap, task)
}

func (h *ThreadSafeTaskHeap) Pop() (Task, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.heap.Len() == 0 {
		return nil, false
	}
	return heap.Pop(&h.heap).(Task), true
}

type BackgroundTasks struct {
	tasks *ThreadSafeTaskHeap

	ctx context.Context

	signal chan struct{}
	stop   chan struct{}

	mu        sync.Mutex
	jobStatus map[string]Status

	cutoffDuration time.Duration
}

func NewBackgroundTasks(ctx context.Context, cutoffDuration time.Duration) *BackgroundTasks {
	q := &BackgroundTasks{
		tasks:          NewThreadSafeHeap(),
		ctx:            ctx,
		signal:         make(chan struct{}),
		stop:           make(chan struct{}),
		jobStatus:      map[string]Status{},
		cutoffDuration: cutoffDuration,
	}

	numOfWorker := 3
	q.startWorkers(numOfWorker)

	go q.periodicCleanup()

	return q
}

func (b *BackgroundTasks) startWorkers(capacity int) {
	for i := 0; i < capacity; i++ {
		go b.worker()
	}
}

func (b *BackgroundTasks) worker() {
	for {
		select {
		case <-b.signal:
			for {
				task, ok := b.tasks.Pop()
				if !ok {
					break
				}

				ctx, cancel := context.WithTimeout(b.ctx, task.Timeout())

				select {
				case <-ctx.Done():
					logging.Infof(b.ctx, "task %s timeout", task.ID)
					b.setStatus(task.ID(), Failed, fmt.Errorf("task %s timeout", task.ID()), "")
				default:
					b.setStatus(task.ID(), task.CurrentStatus(), nil, "")
					if err := task.Execute(ctx); err != nil {
						b.setStatus(task.ID(), Failed, err, "")
					} else {
						if next := task.Next(); next != nil {
							b.Add(next)
						} else {
							if t, ok := task.(*UploadJobLogTask); ok {
								b.setStatus(task.ID(), Completed, nil, t.Url)
							}
						}
					}
				}

				cancel()
			}
		case <-b.stop:
			logging.Infof(b.ctx, "stop background tasks")
			return
		}
	}
}

func (b *BackgroundTasks) Add(task Task) {
	b.tasks.Push(task)

	if _, ok := b.jobStatus[task.ID()]; !ok {
		b.setStatus(task.ID(), Pending, nil, "")
	}

	select {
	case b.signal <- struct{}{}:
	default:
	}
}

func (b *BackgroundTasks) Status(id string) (Status, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	status, ok := b.jobStatus[id]
	return status, ok
}

func (b *BackgroundTasks) StatusList() []Status {
	b.mu.Lock()
	defer b.mu.Unlock()
	var statusList []Status
	for _, status := range b.jobStatus {
		statusList = append(statusList, status)
	}
	return statusList
}

func (b *BackgroundTasks) Stop() {
	close(b.stop)
}

func (b *BackgroundTasks) setStatus(id string, status TaskStatus, err error, url string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.jobStatus[id] = Status{
		ID:        id,
		Status:    status,
		Error:     err,
		Url:       url,
		CreatedAt: time.Now(),
	}
}

func (b *BackgroundTasks) periodicCleanup() {
	ticker := time.NewTicker(b.cutoffDuration)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			b.Cleanup()
		case <-b.stop:
			return
		}
	}
}

func (b *BackgroundTasks) Cleanup() {
	b.mu.Lock()
	defer b.mu.Unlock()

	// cutoff time
	cutoffTime := time.Now().Add(-1 * b.cutoffDuration)

	// Find IDs to remove
	var ids []string
	for id, status := range b.jobStatus {
		if status.CreatedAt.Before(cutoffTime) && status.Status == Completed {
			ids = append(ids, id)
		}
	}

	// Remove the old statuses
	for _, id := range ids {
		delete(b.jobStatus, id)
		removeAll(b.ctx, id)
	}
}

func removeAll(ctx context.Context, id string) {
	p := path.Join(Output, fmt.Sprintf("%s%s", FilePrefix, id))
	if err := os.RemoveAll(p); err != nil {
		logging.Errorf(ctx, "failed to remove all files for %s: %s", id, err)
	}

	p = path.Join(Output, fmt.Sprintf("%s%s.tar.gz", FilePrefix, id))
	if err := os.Remove(p); err != nil {
		logging.Errorf(ctx, "failed to remove the archive %s: %s", id, err)
	}
}

type MockBackgroundTasks struct {
	mock.Mock
}

func (m *MockBackgroundTasks) Status(id string) (Status, bool) {
	args := m.Called(id)
	return args.Get(0).(Status), args.Bool(1)
}
