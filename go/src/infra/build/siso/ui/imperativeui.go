// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ui

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"golang.org/x/term"
)

var width int

type impui struct {
	// Spinner state maintained for long operation.
	quit, done chan struct{}
	started    time.Time
	n          int
}

func (u impui) Run(app *cli.Application) int {
	width, _, _ = term.GetSize(int(os.Stdout.Fd()))
	return subcommands.Run(app, nil)
}

func (u *impui) PrintLines(msgs ...string) {
	if !IsTerminal {
		os.Stdout.Write([]byte(strings.Join(msgs, "\t") + "\n"))
		return
	}
	var buf bytes.Buffer
	if len(msgs) > 0 && msgs[0] == "\n" {
		msgs = msgs[1:]
	} else {
		// Clear the last N lines, where N is len(msgs).
		for i := 0; i < len(msgs)-1; i++ {
			fmt.Fprintf(&buf, "\r\033[K\033[A")
		}
		fmt.Fprintf(&buf, "\r\033[K")
	}
	for i, msg := range msgs {
		if msg == "" {
			continue
		}
		// Truncate in middle if too long, unless terminated with newline.
		// If printing last message, don't truncate if any newline.
		if width > 4 && len(msg)+3 > width-1 && ((width-4)/2) < len(msg) &&
			((i < len(msgs)-1 && !strings.Contains(msg[:len(msg)-1], "\n")) ||
				(i == len(msgs)-1 && !strings.Contains(msg, "\n"))) {
			n := (width - 4) / 2
			msg = msg[:n] + "..." + msg[len(msg)-n:]
		}
		if i > 0 {
			fmt.Fprintln(&buf)
		}
		fmt.Fprint(&buf, msg)
	}
	os.Stdout.Write(buf.Bytes())
}

func (s *impui) StartSpinner(format string, args ...any) {
	s.started = time.Now()
	fmt.Printf(format, args...)
	if !IsTerminal {
		return
	}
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

func (s *impui) StopSpinner(err error) {
	if IsTerminal {
		close(s.quit)
		<-s.done
	}
	if err != nil {
		fmt.Printf("\bfailed %s %v\n", time.Since(s.started), err)
		return
	}
	fmt.Printf("\bdone %s\n", time.Since(s.started))
}
