package qslib

import (
	"time"
)

type RequestID string

type TaskRequest struct {
	ID          RequestID
	AccountID   AccountID
	EnqueueTime time.Time
}

type RunningTask struct {
	Cost     QuotaVector
	Request  *TaskRequest
	Priority int
}
