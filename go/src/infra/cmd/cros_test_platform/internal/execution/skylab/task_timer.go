package skylab

import "time"

type timeConstraints struct {
	ctpCreated          time.Time
	ctpStarted          time.Time
	ctpExecutionTimeout time.Duration
	requestTimeout      time.Duration
}

const (
	taskCleanupGracePeriod = 5 * time.Minute
	// A value of 0 is interpreted as no timeout being set.
	// Thus always return at least minimumTimeout if a longer
	// timeout is not possible.
	minimumTimeout = 2 * time.Minute
)

// GetDeadline returns a deadline for the task to finish
// assuming it is created now.
//
// Returns the "zero" time if no deadline is set.
func (t *timeConstraints) GetDeadline(now time.Time) time.Time {
	var d time.Time
	if !t.ctpCreated.IsZero() && t.requestTimeout > 0 {
		d = t.ctpCreated.Add(t.requestTimeout - taskCleanupGracePeriod)
	}
	if !t.ctpStarted.IsZero() && t.ctpExecutionTimeout > 0 {
		d = t.ctpStarted.Add(t.ctpExecutionTimeout - taskCleanupGracePeriod)
	}
	return d
}

// GetSchedulingTimeout returns a sensible scheduling timeout for
// a task created now.
//
// Returns 0 timeout iff no timeout is set.
// Returns a small non-0 timeout in case the timeout constraint has already
// expired.
//
// The scheduling timeout is more relaxed than Deadline() and the task
// should still finish by Deadline() if it executes.
func (t *timeConstraints) GetSchedulingTimeout(now time.Time) time.Duration {
	return t.getTimeout(now)
}

// GetExecutionTimeout returns a sensible execution timeout for a
// task created now.
//
// Returns 0 timeout iff no timeout is set.
// Returns a small non-0 timeout in case the timeout constraint has already
// expired.
//
// The execution timeout is more relaxed than Deadline() and the task
// should still finish by Deadline() if it executes.
func (t *timeConstraints) GetExecutionTimeout(now time.Time) time.Duration {
	return t.getTimeout(now)
}

func (t *timeConstraints) getTimeout(now time.Time) time.Duration {
	if t.requestTimeout == 0 && t.ctpExecutionTimeout == 0 {
		return 0
	}

	sinceCreation := now.Sub(t.ctpCreated)
	if sinceCreation >= 0 && t.requestTimeout > sinceCreation {
		return t.requestTimeout - sinceCreation
	}
	sinceStart := now.Sub(t.ctpStarted)
	if sinceStart >= 0 && t.ctpExecutionTimeout > sinceStart {
		return t.ctpExecutionTimeout - sinceStart
	}
	return minimumTimeout
}
