// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package track implements shared tracking functionality for the Tricium service modules.
package track

import (
	"time"
)

// Run tracks the processing of one analysis request.
// Stored under the 'Run' entity in datastore.
type Run struct {
	// Unique ID for this run.
	ID string
	// The time when the corresponding request was received, time recorded in the reporter.
	Received time.Time
	// State of this run; received, launched, or done-*, with done indicating success.
	State RunState
	// The Tricium connected project receiving the request.
	Project string
	// The file paths listed in the request.
	Files []string
	// Git repository hosting files in the request.
	GitRepo string
	// Git ref to use in the Git repo.
	GitRef string
}

// RunState specifies the state of a run, analyzer, or worker.
type RunState uint8

const (
	// Received is for when an analysis request has been received.
	Received RunState = iota + 1
	// Launched is for when the workflow of a request has been launched.
	Launched
	// DoneSuccess is for when a workflow, analyzer, or worker has successfully completed.
	DoneSuccess
	// DoneFailure is for when a workflow, analyzer, or worker has completed with failure.
	// For an analyzer or workflow, this state is aggregated from underlying worker or analyzers.
	// A worker is considered to have completed with failure if it has produced results, when
	// those results are comments.
	DoneFailure
	// DoneException is for when a workflow, analyzer, or worker has completed with an exception.
	// Any non-zero exit code of a worker is considered an exception.
	// For an analyzer or workflow, this state is aggregated from underying workers or analyzers.
	DoneException
)

// Analyzer tracks the execution of an analyzer. This may happen in one or more
// workers, each running on different platforms.
// Stored under the entity 'Analyzer' in datastore, with a 'Run' parent entity.
type Analyzer struct {
	// The name of the analyzer. The workflow for a run may have several
	// workers for one analyzer, each running on different platforms.
	Name string
	// The state of this analyzer run; launched, or done-*, with done indicating success.
	// This state is an aggregation of the run state of analyzer workers.
	State RunState
}

// Worker tracks the execution of a worker.
// Stored under the entity 'Worker' in datastore, with an 'Analyzer' parent entity.
type Worker struct {
	// The name of the worker. Same as that used in the workflow configuration.
	Name string
	// The state of this worker run; launched, or done-*, with done indicating success.
	State RunState
	// The name of the platform configuration used for the swarming task of this worker.
	Platform string
	// The isolated input provided to the corresponding swarming task.
	IsolatedInput string
	// The isolated output collected from the corresponding swarming task.
	IsolatedOutput string
	// The names of the succeeding workers of this worker in the workflow.
	Next []string
	//  The exit code of the corresponding swarming task.
	ExitCode int
	// The task URL of the corresponding swarming task.
	TaskURL string
}
