// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package action

import (
	"context"
	"testing"
)

func TestRunExecGood(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	in := &Input{}
	execGood := "good"
	execBad := "bad"
	execMap[execGood] = func(ctx context.Context, in *Input) *Result {
		return &Result{
			Status:      StatusPass,
			Description: "Passed",
		}
	}
	execMap[execBad] = func(ctx context.Context, in *Input) *Result {
		return &Result{
			Status:      StatusFail,
			Description: "Failed",
		}
	}
	// Incorrect name
	r := RunExec(ctx, "wrong_name", in)
	if r.Status != StatusFail {
		t.Errorf("Expected to have status Fail")
	}
	if r.Description != "Execution part: 'wrong_name' not found" {
		t.Errorf("Did not have expected the description")
	}

	// Good exec
	r = RunExec(ctx, execGood, in)
	if r.Status != StatusPass {
		t.Errorf("Expected to have status Pass")
	}
	if r.Description != "Passed" {
		t.Errorf("Did not have expected the description")
	}

	// Bad exec
	r = RunExec(ctx, execBad, in)
	if r.Status != StatusFail {
		t.Errorf("Expected to have status Fail")
	}
	if r.Description != "Failed" {
		t.Errorf("Did not have expected the description")
	}
}
