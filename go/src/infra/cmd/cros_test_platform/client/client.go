// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package client provides go binding for executing cros_test_platform via
// exec.Command
package client

import "os/exec"

// Step picks the cros_test_platform subcommand to execute.
type Step string

const (
	// Enumerate returns test metadata for a cros_test_platform request.
	Enumerate Step = "enumerate"
	// SkylabExecute runs enumerated tests on Skylab-Swarming.
	SkylabExecute Step = "skylab-execute"
)

// Args contains the command line arguments for cros_test_platform execution.
type Args struct {
	Step       Step
	InputJSON  string
	OutputJSON string
}

// Command constructs an exec.Cmd to run cros_test_platform with provided Args.
func Command(a *Args) *exec.Cmd {
	return exec.Command(
		commandName,
		string(a.Step),
		"-input_json", a.InputJSON,
		"-output_json", a.OutputJSON,
	)
}

const commandName = "cros_test_platform"
