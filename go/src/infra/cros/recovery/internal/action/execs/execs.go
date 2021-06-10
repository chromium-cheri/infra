// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package execs provides collection of execution functions for actions and ability to execute them.
package execs

import (
	"context"
	"fmt"

	"infra/cros/recovery/tlw"
)

// exec represents execution point on Action to perform the action.
// The single exec can be associated with one or more actions.
type exec func(ctx context.Context, dut *tlw.Dut, access tlw.Access) *Result

var (
	execMap = make(map[string]exec)
)

// Run executes exec function registered by name.
func Run(ctx context.Context, name string, dut *tlw.Dut, access tlw.Access) *Result {
	e, ok := execMap[name]
	if !ok {
		return &Result{
			Status:      StatusFail,
			Explanation: fmt.Sprintf("Exec %q: function not found", name),
		}
	}
	return e(ctx, dut, access)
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
}
