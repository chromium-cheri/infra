// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build windows

// Package subcmds contains functionality around subcommands of Satlab CLI.
package subcmds

import (
	"github.com/maruel/subcommands"
)

// ccdBase is a placeholder command for ccd command.
type ccdBase struct {
	subcommands.CommandRunBase
}

// Run transfers control to a subcommand.
func (c *ccdBase) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	panic("not supported on Windows")
}