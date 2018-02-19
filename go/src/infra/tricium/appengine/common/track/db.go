// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package track

import (
	ds "go.chromium.org/gae/service/datastore"

	"golang.org/x/net/context"
)

// FetchFunctionRuns returns a slice of all FunctionRuns for a run.
func FetchFunctionRuns(c context.Context, runID int64) ([]*FunctionRun, error) {
	query := ds.NewQuery("FunctionRun").Ancestor(WorkflowRunKey(c, runID))
	var functionRuns []*FunctionRun
	if err := ds.GetAll(c, query, &functionRuns); err != nil {
		return nil, err
	}
	return functionRuns, nil
}

// FetchComments returns a slice of all Comments for a run.
func FetchComments(c context.Context, runID int64) ([]*Comment, error) {
	query := ds.NewQuery("Comment").Ancestor(WorkflowRunKey(c, runID))
	var comments []*Comment
	if err := ds.GetAll(c, query, &comments); err != nil {
		return nil, err
	}
	return comments, nil
}

// AnalyzeRequestKey returns the AnalyzeRequest key for a run.
func AnalyzeRequestKey(c context.Context, runID int64) *ds.Key {
	return ds.NewKey(c, "AnalyzeRequest", "", runID, nil)
}

// WorkflowRunKey returns the WorkflowRunKey key for a run.
func WorkflowRunKey(c context.Context, runID int64) *ds.Key {
	return ds.NewKey(c, "WorkflowRun", "", 1, AnalyzeRequestKey(c, runID))
}

// FunctionRunKey returns the FunctionRunKey key for a function.
func FunctionRunKey(c context.Context, runID int64, functionName string) *ds.Key {
	return ds.NewKey(c, "FunctionRun", functionName, 0, WorkflowRunKey(c, runID))
}

// WorkerRunKey returns the WorkerRunKey key for a worker.
func WorkerRunKey(c context.Context, runID int64, functionName, workerName string) *ds.Key {
	return ds.NewKey(c, "WorkerRun", workerName, 0, FunctionRunKey(c, runID, functionName))
}
