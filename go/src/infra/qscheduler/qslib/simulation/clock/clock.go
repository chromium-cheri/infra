package clock

import (
	"container/heap"
	"context"
	"sync"
	"time"
)

// Clock provides an interface similar to "time" with the following additions:
// 1) It allows for a supplied context.Context to be used to cancel an open
//    .After timer.
// 2) An implementation backed by the system clock is supplied (see)
//    NewSystemClock.
// 3) A mock implementation is provided which is useful both for tests and
//    for simulations that require deterministic delivery of .After triggers.
//    See MockClock and NewMockClock.
type Clock interface {
	// Now returms the current time.
	Now() time.Time

	// After returns a channel that outputs the current time after duration
	// d has elapsed.
	//
	// If the context ctx is closed prior to that, then the
	// channel is closed.
	//
	// It is important to read from the returned channel, or to cancel
	// the supplied context. Otherwise, MockClock.Add will hang.
	// For instance:
	//
	// Don't do this:
	// func foo(clk Clock) {
	//    a := clk.After(1 * time.Second)
	//    select {
	//				case t, ok <-a:
	//						// do something
	//        default:
	//            return // channel a was never read from
	//    }
	// }
	//
	// For convenince, a helper is provided which will reap a channel in a
	// separate goroutine.
	//
	// Instead do this:
	// func foo(clk Clock) {
	//    a := clk.After(1 * time.Second)
	//    defer Reap(a) // Ensure that we eventually read from a.
	//    select {
	//				case t, ok <-a:
	//						// do something
	//        default:
	//            return
	//    }
	// }
	After(ctx context.Context, d time.Duration) <-chan time.Time
}

// SystemClock is an implementation of Clock that is backed by the system
// clock.
type SystemClock struct{}

// NewSystemClock returns a new system clock.
func NewSystemClock() Clock {
	return &SystemClock{}
}

// Now implmements Clock.Now
func (s *SystemClock) Now() time.Time {
	return time.Now()
}

// After implmements Clock.After
func (s *SystemClock) After(ctx context.Context, d time.Duration) <-chan time.Time {
	c := make(chan time.Time, 1)
	timer := time.NewTimer(d)
	go func() {
		select {
		case <-ctx.Done():
			// pass
		case t, ok := <-timer.C:
			if ok {
				c <- t
			}
		}
		close(c)
		timer.Stop()
	}()
	return c
}

// MockClock is a Clock that is not backed by the system clock, but is instead
// incremented forward in time by calls to Add.
type MockClock interface {
	Clock

	// Add moves the mock clock forward in time by the given duration.
	//
	// This call blocks on the delivery of any timers that are triggered as a
	// result, and timers are guaranteed to be delivered in order (order for
	// simultaneous triggers is undefined).
	Add(d time.Duration)

	// TODO: Add a close method.
}

// NewMockClock returns a new MockClock, with the specified starting time.
func NewMockClock(now time.Time) MockClock {
	return &mockClock{
		now,
		make([]mockTimer, 0),
		&sync.Mutex{},
		&sync.Mutex{},
	}
}

type mockTimer struct {
	// triggerTime is the earliest time at which timer should trigger.
	triggerTime time.Time

	// output is the channel on which timer should signal. This is the
	// same channel that the caller to .After is reading from.
	output chan<- time.Time

	// done is a signal channel that is closed after the timer signal, used
	// internally for resource cleanup.
	done chan<- bool

	// cancelled is a signal channel that is closed to indicate that the timer
	// has been cancelled, and thus no signal should be output for it.
	cancelled <-chan bool
}

type mockClock struct {
	// now is the clock's current time.
	now time.Time

	// timerheap is a min-heap (ordered by trigger time) of timers that
	// have been created for this clock.
	timerHeap timerHeap

	// heapLock is a lock that must be held when reading or writing from
	// timerHeap
	heapLock *sync.Mutex

	// nowLock is a lock that must be held when reading or writing from now
	nowLock *sync.Mutex
}

// Now implmements Clock.Now
func (m *mockClock) Now() time.Time {
	// TODO: acquiring the lock here is probably unnecessary, consider dropping
	// it.
	m.nowLock.Lock()
	defer m.nowLock.Unlock()
	return m.now
}

type timerHeap []mockTimer

// Heap interface implementation adapted from
// https://golang.org/pkg/container/heap/#pkg-examples
func (h timerHeap) Len() int           { return len(h) }
func (h timerHeap) Less(i, j int) bool { return h[i].triggerTime.Before(h[j].triggerTime) }
func (h timerHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *timerHeap) Push(x interface{}) {
	*h = append(*h, x.(mockTimer))
}
func (h *timerHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func (m *mockClock) After(ctx context.Context, d time.Duration) <-chan time.Time {
	c := make(chan time.Time)
	done := make(chan bool)
	contextEnded := make(chan bool)

	m.nowLock.Lock()
	triggerTime := m.now.Add(d)
	m.nowLock.Unlock()

	mc := mockTimer{triggerTime, c, done, contextEnded}

	// Push timer onto the heap.
	func() {
		m.heapLock.Lock()
		defer m.heapLock.Unlock()
		heap.Push(&m.timerHeap, mc)
	}()

	// Start a go goroutine.
	go func() {
		select {
		case <-ctx.Done():
			close(contextEnded)
		case <-done:
			// pass
		}
	}()

	return c
}

func (m *mockClock) Add(d time.Duration) {
	m.nowLock.Lock()
	m.now = m.now.Add(d)
	now := m.now
	m.nowLock.Unlock()

	expired := getExpiredTimers(&m.timerHeap, m.heapLock, now)
	for _, t := range expired {
		select {
		case <-t.cancelled:
			// pass
		case t.output <- m.now:
			// pass
		}
		close(t.done)
		close(t.output)
	}
}

func getExpiredTimers(th *timerHeap, heapLock *sync.Mutex, now time.Time) []mockTimer {
	heapLock.Lock()
	heapLock.Unlock()

	timers := make([]mockTimer, 0)
	for len(*th) > 0 && !(*th)[0].triggerTime.After(now) {
		t := heap.Pop(th).(mockTimer)
		timers = append(timers, t)
	}
	return timers
}

// Reap launches a background routine to ensure that the given channel is
// fully read from.
//
// This should be used with channels returned by Clock.After.
// Do not use this for other channels, especially of non-finite length, or
// an infinite loop will arise.
func Reap(c <-chan time.Time) {
	go func() {
		for range c {
		}
	}()
}
