// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build !windows
package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// pgrep is a wrapper of `pgrep` command.
func pgrep(pattern string) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// --oldest is needed for 'keepalived' which forks a child process.
	out, err := exec.CommandContext(ctx, "pgrep", "--full", "--oldest", pattern).Output()
	if err != nil {
		return 0, fmt.Errorf("pgrep -f %q: %s", pattern, err)
	}
	return strconv.Atoi(strings.TrimRight(string(out), "\n"))
}

// sendSIGHUPToProcess sends SIGHUP to the process identified by pattern.
func sendSIGHUPToProcess(procPattern string) error {
	pid, err := pgrep(procPattern)
	if err != nil {
		return fmt.Errorf("send SIGHUP to %q: %s", procPattern, err)
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("send SIGHUP to %q (pid %d): %s", procPattern, pid, err)
	}
	return p.Signal(unix.SIGHUP)
}
