// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ui

import (
	"bytes"
	"fmt"
	"os"
	"time"

	"github.com/muesli/termenv"
	"golang.org/x/term"
)

type termSpinner struct {
	quit, done chan struct{}
	started    time.Time
	n          int
}

// Start starts the spinner.
func (s *termSpinner) Start(format string, args ...any) {
	s.started = time.Now()
	fmt.Printf(format, args...)
	s.quit = make(chan struct{})
	s.done = make(chan struct{})
	fmt.Printf(" ")
	go func() {
		defer close(s.done)
		for {
			select {
			case <-s.quit:
				return
			case <-time.After(1 * time.Second):
				const chars = `/-\|`
				fmt.Printf("\b%c", chars[s.n])
				s.n++
				if s.n >= len(chars) {
					s.n = 0
				}
			}
		}
	}()
}

// Stop stops the spinner.
func (s *termSpinner) Stop(err error) {
	close(s.quit)
	<-s.done
	if err != nil {
		fmt.Printf("\bfailed %s %v\n", time.Since(s.started), err)
		return
	}
	fmt.Printf("\bdone %s\n", time.Since(s.started))
}

// TermUI is a terminal-based UI.
type TermUI struct {
	output          *termenv.Output
	width           int
	restoreTerminal func() error
}

// Init inits the UI.
func (t *TermUI) Init() error {
	t.output = termenv.NewOutput(os.Stdout)
	t.width, _, _ = term.GetSize(int(os.Stdout.Fd()))

	// Required for Windows. Is a no-op on other platforms.
	var err error
	t.restoreTerminal, err = termenv.EnableVirtualTerminalProcessing(t.output)
	if err != nil {
		return fmt.Errorf("failed to init terminal: %w", err)
	}
	return nil
}

// Restore performs any work needed to restore the environment to its previous state.
func (t TermUI) Restore() error {
	return t.restoreTerminal()
}

// OutputProfile returns a termenv.Profile with the correct color profile for the current environment.
// It also respects user choice to disable color using environment variables such as
// NO_COLOR (https://no-color.org/) and CLICOLOR/CLICOLOR_FORCE (https://bixense.com/clicolors/).
func (t TermUI) ColorProfile() termenv.Profile {
	return t.output.EnvColorProfile()
}

// PrintLines implements the ui.ui interface.
// If msgs starts with \n, it will print from the current line.
// Otherwise, it will replace the last N lines, where N is len(msgs).
func (t *TermUI) PrintLines(msgs ...string) {
	var buf bytes.Buffer
	if len(msgs) > 0 && msgs[0] == "\n" {
		msgs = msgs[1:]
	} else {
		t.output.ClearLines(len(msgs) - 1)
		fmt.Fprintf(&buf, "\r")
	}
	writeLinesMaxWidth(&buf, msgs, t.width)
	os.Stdout.Write(buf.Bytes())
}

// NewSpinner returns a terminal-based spinner.
func (TermUI) NewSpinner() spinner {
	return &termSpinner{}
}
