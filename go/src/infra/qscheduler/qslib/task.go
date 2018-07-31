package qslib

import (
	"time"
)

// RequestID is an opaque globally unique identifier for a task request.
type RequestID string

// TaskRequest represents a requested task in the queue, and refers to the
// quota account to run it against. Note: this representation intentionally
// excludes most of the details of a true Swarming task request.
type TaskRequest struct {
	ID          RequestID
	AccountID   AccountID
	EnqueueTime time.Time
}

// RunningTask represents a task that has been assigned to a worker and is
// now running.
type RunningTask struct {
	Cost     QuotaVector  // The total cost that has been spent on this RunningTask.
	Request  *TaskRequest // The request that this running task corresponds to.
	Priority int          // The current priority level of the running task.
}
