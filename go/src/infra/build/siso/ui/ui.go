// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package ui provides user interface functionalities.
package ui

import (
	"os"

	"golang.org/x/term"
)

type Subcommand func() int

type Ui interface {
	PrintLines(msgs []string)
	Run(subcmd Subcommand) int
}

var (
	// IsTerminal indicates the stdout is terminal or not.
	IsTerminal = term.IsTerminal(int(os.Stdout.Fd()))
	ui         Ui
	width      int
)

func init() {
	if !IsTerminal {
		return
	}
	width, _, _ = term.GetSize(int(os.Stdout.Fd()))
	ui = &declui{}
}

// PrintLines prints message lines.
// If msgs starts with \n, it will print from the current line.
// Otherwise, it will replaces the last N lines, where N is len(msgs).
func PrintLines(msgs ...string) {
	ui.PrintLines(msgs)
}

func Run(subcmd Subcommand) int {
	return ui.Run(subcmd)
}
