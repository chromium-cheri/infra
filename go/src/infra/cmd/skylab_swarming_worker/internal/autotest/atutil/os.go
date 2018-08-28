// Copyright 2018 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package atutil

import (
	"context"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// killTimeout is the duration between sending SIGTERM and SIGKILL
// when a process is aborted.
const killTimeout = 6 * time.Second

// appendToFile appends a string to a file.
// The file is not created if it does not exist.
func appendToFile(path string, s string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0666)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err = f.WriteString(s); err != nil {
		return err
	}
	return nil
}

// runWithAbort runs an exec.Cmd with context cancellation/aborting.
// The command will have been waited for when this function returns.
// This function returns an error if the command failed to start.
func runWithAbort(ctx context.Context, cmd *exec.Cmd, r *Result) error {
	name := filepath.Base(cmd.Path)
	if err := cmd.Start(); err != nil {
		return err
	}
	r.Started = true
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	select {
	case <-ctx.Done():
		log.Printf("Aborting command %s", name)
		r.Aborted = true
		terminate(cmd, exited)
	case <-exited:
	}
	return nil
}

// terminate terminates a command using SIGTERM and then SIGKILL.
// exited is a channel that is closed when the command is waited for.
// The command will have been waited for when this function returns.
func terminate(cmd *exec.Cmd, exited <-chan struct{}) {
	name := filepath.Base(cmd.Path)
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		log.Printf("Failed to SIGTERM command %s: %s", name, err)
	}
	select {
	case <-time.After(killTimeout):
		sigkill(cmd)
		<-exited
	case <-exited:
	}
}

// sigkill sends SIGKILL to a command.
func sigkill(cmd *exec.Cmd) {
	name := filepath.Base(cmd.Path)
	log.Printf("SIGKILLing %s", name)
	if err := cmd.Process.Kill(); err != nil {
		// Something has gone really wrong, blow up.
		log.Panicf("Failed to SIGKILL ¯\\_(ツ)_/¯")
	}
}

// linkFile creates a link to src at dst, removing dst first if it
// exists.
func linkFile(src string, dst string) error {
	if sameFile(src, dst) {
		return nil
	}
	_ = os.Remove(dst)
	return os.Link(src, dst)
}

// sameFile returns true if a and b are the same file.  This function
// returns false if an error occurred (e.g., permission or
// nonexistent).
func sameFile(a string, b string) bool {
	ai, err := os.Stat(a)
	if err != nil {
		return false
	}
	bi, err := os.Stat(b)
	if err != nil {
		return false
	}
	return os.SameFile(ai, bi)
}
