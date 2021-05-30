// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package action

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/tlw"
)

// Status represents result status of an action.
type Status string

const (
	Status_PASS Status = "pass"
	Status_FAIL Status = "fail"
)

var (
	execMap = make(map[string]Exec)
)

// Exec represents execution point on Action to perfrom the action.
// The single Exec can be associated with one or more actions.
type Exec func(ctx context.Context, a *Input) *Result

// Input holds input data for the action.
type Input struct {
	Dut       *tlw.Dut
	TlwAccess tlw.Access
}

// Result holds result information of an action.
type Result struct {
	Status Status
	// True if the action skipped execution as not applicable for some reason.
	// The reason will be provided by description
	Skipped bool
	// Detailed information of the reason if action was skipped or failed.
	Description string
	// NextActionUsed tells that NextActions collection used to try to make the action pass.
	// The NextActions used only when Action fail to be pass from first attemp.
	NextActionUsed bool
}

// Run executes execution function registered by name.
// Action config hold infoction which execution function mapped to action and this function just execute it by provided name.
func RunExec(ctx context.Context, execName string, in *Input) (*Result, error) {
	exec, ok := execMap[execName]
	if !ok {
		return nil, errors.Reason("Execution part: %s not found", execName).Err()
	}
	return exec(ctx, in), nil
}
