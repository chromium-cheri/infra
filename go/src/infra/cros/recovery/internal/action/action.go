// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package action

import (
	"context"
	"fmt"

	"infra/cros/recovery/internal/tlw"
)

// Exec represents execution point on Action to perfrom the action.
// The single Exec can be associated with one or more actions.
type Exec func(ctx context.Context, in *Input) *Result

// Input holds input data for the action.
type Input struct {
	Dut       *tlw.Dut
	TlwAccess tlw.Access
}

// Status represents result status of an action.
type Status string

const (
	StatusPass Status = "pass"
	StatusFail Status = "fail"
)

// Result holds result information of an action.
type Result struct {
	Status Status
	// True if the action skipped execution as not applicable for some reason.
	// The reason will be provided by description
	Skipped bool
	// Detailed information of the reason if action was skipped, failed or some notes.
	Explanation string
	// NextActionUsed tells that NextActions collection used to try to make the action pass.
	// The NextActions used only when Action fail to be pass from first attemp.
	NextActionUsed bool
}

var (
	execMap = make(map[string]Exec)
)

// Run executes execution function registered by name.
// Action config hold infoction which execution function mapped to action and this function just execute it by provided name.
func RunExec(ctx context.Context, execName string, in *Input) *Result {
	exec, ok := execMap[execName]
	if !ok {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("RunExec %q: unknown exec function", execName),
		}
	}
	return exec(ctx, in)
}
