// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package ui provides user interface functionalities.
package ui

import (
	"os"

	"go.chromium.org/luci/common/cli"
	"golang.org/x/term"
)

type Subcommand func() int

type Ui interface {
	Run(app *cli.Application) int
	PrintLines(msgs ...string)
	StartSpinner(format string, args ...any)
	StopSpinner(err error)
}

var (
	// IsTerminal indicates the stdout is terminal or not.
	IsTerminal = term.IsTerminal(int(os.Stdout.Fd()))
	ui         Ui
)

func init() {
	if !IsTerminal {
		return
	}
	if os.Getenv("SISO_UI") == "declui" {
		ui = &declui{}
	} else {
		ui = &impui{}
	}
}

// PrintLines prints message lines.
// If msgs starts with \n, it will print from the current line.
// Otherwise, it will replaces the last N lines, where N is len(msgs).
func PrintLines(msgs ...string) {
	ui.PrintLines(msgs...)
}

// Run will execute the given application with the current ui.
func Run(app *cli.Application) int {
	return ui.Run(app)
}

// Spinner is a legacy shim for spinner operations.
type Spinner struct{}

// Start starts the spinner.
func (s *Spinner) Start(format string, args ...any) {
	ui.StartSpinner(format, args...)
}

// Stop stops the spinner.
func (s *Spinner) Stop(err error) {
	ui.StopSpinner(err)
}
