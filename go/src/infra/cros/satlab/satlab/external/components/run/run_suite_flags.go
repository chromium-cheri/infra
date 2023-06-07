// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package run

import (
	"github.com/maruel/subcommands"
)

// RunFlags holds the flags necessary for test execution
type RunFlags struct {
	subcommands.CommandRunBase

	Model     string
	Board     string
	Milestone string
	Build     string
	Pool      string
	Suite     string
	Test      string
	Harness   string
	TestArgs  string
	SatlabId  string
}

// registerRunFlags registers the test execution flags.
func registerRunFlags(c *Run) {
	c.Flags.StringVar(&c.Suite, "suite", "", "test Suite to execute")
	c.Flags.StringVar(&c.Test, "test", "", "individual test to execute")
	c.Flags.StringVar(&c.Model, "model", "", "model specifies what model a test should run on")
	c.Flags.StringVar(&c.Board, "board", "", "board is the board to run against")
	c.Flags.StringVar(&c.Milestone, "milestone", "", "milestone of the ChromeOS image")
	c.Flags.StringVar(&c.Build, "build", "", "build version of the ChromeOS image")
	c.Flags.StringVar(&c.Pool, "pool", "", "pool specifies what `label-pool` dimension we should run a test on")
	c.Flags.StringVar(&c.Harness, "harness", "", "test harness to use for test execution")
	c.Flags.StringVar(&c.TestArgs, "testArgs", "", "test args to use for test execution")
	c.Flags.StringVar(&c.SatlabId, "satlabId", "", "id of satlab box to execute tests on (e.g. 'satlab-XXXXXXXXX')")
}
