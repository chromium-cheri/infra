// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package action

// Status represents result status of an action.
type Status string

const (
	Status_PASS Status = "pass"
	Status_FAIL Status = "fail"
)

// Exec represents execution point on Action to perfrom the action.
// The single Exec can be associated with one or more actions.
type Exec func(*tls.Dut) ActionResult

// Action holds info of action.
type Action struct {
	// Unique code of action.
	code string
	// Execution function of action which contains logic represented by this action.
	check ActionExec
	// List of action codes which has to be passed to start execution of this action.
	dependencies []string
	// Actions which will be executed if the check faction returns fail status.
	nextActions []string
}

// Result holds result information of an action.
type Result struct {
	status ActionStatus
	// True if the action skipped execution as not applicable for some reason.
	// The reason will be provided by description
	skipped bool
	// Detailed information of the reason if action was skipped or failed.
	description string
}
