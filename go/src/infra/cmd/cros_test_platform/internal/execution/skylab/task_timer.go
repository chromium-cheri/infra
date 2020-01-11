package skylab

import "time"

type taskTimer struct {
	ctpCreated time.Time
	ctpStarted time.Time

	ctpExecutionTimeout time.Duration
	requestTimeout      time.Duration
}

// GetDeadline returns a deadline for the task to finish
// assuming it is created now.
func (t *taskTimer) GetDeadline(now time.Time) time.Time {
	return now
}

// GetSchedulingTimeout returns a sensible scheduling timeout for
// a task created now.
//
// The scheduling timeout is more relaxed than Deadline() and the task
// should still finish by Deadline() if it executes.
func (t *taskTimer) GetSchedulingTimeout(now time.Time) time.Duration {
	return time.Duration(0)
}

// GetExecutionTimeout returns a sensible execution timeout for a
// task created now.
//
// The execution timeout is more relaxed than Deadline() and the task
// should still finish by Deadline() if it executes.
func (t *taskTimer) GetExecutionTimeout(now time.Time) time.Duration {
	return time.Duration(0)
}
