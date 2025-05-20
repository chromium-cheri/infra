// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package task

import (
	"context"
	"fmt"
	"github.com/stretchr/testify/mock"
	"sync"

	"go.chromium.org/infra/cros/satlab/common/utils/executor"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

type Status struct {
	Completed bool
	Error     error
	Url       string
}

type BackgroundTasks struct {
	tasks chan interface{}
	c     context.Context
	wg    sync.WaitGroup
	t     map[string]Status
	quit  chan interface{}
}

const chanBufferSize = 5

func NewBackgroundTasks(ctx context.Context) *BackgroundTasks {
	q := &BackgroundTasks{
		tasks: make(chan interface{}, chanBufferSize),
		c:     ctx,
		t:     make(map[string]Status),
		quit:  make(chan interface{}),
		wg:    sync.WaitGroup{},
	}

	go func() {
		for {
			logging.Infof(ctx, "len of tasks %d", len(q.tasks))
			select {
			case <-q.quit:
				return
			case task := <-q.tasks:
				logging.Infof(ctx, "execute task: %v", task)
				if err := q.execute(task); err != nil {
					q.setError(task, err)
				}
				q.wg.Done()
			}
		}
	}()

	return q
}

func (b *BackgroundTasks) Add(task interface{}) error {
	if len(b.tasks) > chanBufferSize-2 {
		return errors.New("can't add task because the system is busy, please try again later.")
	}
	b.wg.Add(1)
	switch task.(type) {
	case DownloadJobLogsTask:
		b.t[task.(DownloadJobLogsTask).Id] = Status{Completed: false}
	case ZipJobLogTask:
		b.t[task.(ZipJobLogTask).Id] = Status{Completed: false}
	case UploadJobLogTask:
		b.t[task.(UploadJobLogTask).Id] = Status{Completed: false}
	default:
		return errors.New(fmt.Sprintf("un-support task type: %T", task))
	}
	logging.Infof(b.c, "len of tasks %d, add task: %v", len(b.tasks), task)
	b.tasks <- task
	logging.Infof(b.c, "add task: %v completed", task)
	return nil
}

func (b *BackgroundTasks) Status(id string) (Status, bool) {
	val, ok := b.t[id]
	return val, ok
}

func (b *BackgroundTasks) Wait() {
	b.wg.Wait()
}

func (b *BackgroundTasks) Stop() {
	close(b.quit)
}

func (b *BackgroundTasks) setError(task interface{}, err error) {
	logging.Infof(b.c, "set error for task: %v, error: %v", task, err.Error())
	switch task.(type) {
	case DownloadJobLogsTask:
		b.t[task.(DownloadJobLogsTask).Id] = Status{Completed: false, Error: err}
	case ZipJobLogTask:
		b.t[task.(ZipJobLogTask).Id] = Status{Completed: false, Error: err}
	case UploadJobLogTask:
		b.t[task.(UploadJobLogTask).Id] = Status{Completed: false, Error: err}
	}
}

func (b *BackgroundTasks) execute(task interface{}) error {
	switch task.(type) {
	case DownloadJobLogsTask:
		logging.Infof(b.c, "downloading logs for %s", task.(DownloadJobLogsTask).Id)
		if err := DownloadLogs(b.c, &executor.ExecCommander{}, task.(DownloadJobLogsTask)); err != nil {
			return err
		}
		logging.Infof(b.c, "download logs for %s completed", task.(DownloadJobLogsTask).Id)

		newTask := ZipJobLogTask{
			Id:   task.(DownloadJobLogsTask).Id,
			Path: task.(DownloadJobLogsTask).Payload.Path,
			Out:  "/tmp/",
		}
		if err := b.Add(newTask); err != nil {
			return err
		}
	case ZipJobLogTask:
		logging.Infof(b.c, "zipping logs for %s", task.(ZipJobLogTask).Id)
		file, err := ZipLog(b.c, task.(ZipJobLogTask))
		if err != nil {
			return err
		}
		logging.Infof(b.c, "zipping logs for %s completed", task.(ZipJobLogTask).Id)

		newTask := UploadJobLogTask{
			Id:   task.(ZipJobLogTask).Id,
			File: file,
		}
		if err := b.Add(newTask); err != nil {
			return err
		}
	case UploadJobLogTask:
		logging.Infof(b.c, "uploading logs for %s", task.(UploadJobLogTask).Id)
		url, err := UploadLog(b.c, task.(UploadJobLogTask))
		if err != nil {
			return err
		}
		logging.Infof(b.c, "upload logs for %s completed", task.(UploadJobLogTask).Id)
		b.t[task.(UploadJobLogTask).Id] = Status{Completed: true, Url: url}
	default:
		logging.Errorf(b.c, "un-support task type: %T", task)
		return errors.New(fmt.Sprintf("un-support task type: %T", task))
	}

	return nil
}

type MockBackgroundTasks struct {
	mock.Mock
}

func (m *MockBackgroundTasks) Status(id string) (Status, bool) {
	args := m.Called(id)
	return args.Get(0).(Status), args.Bool(1)
}
