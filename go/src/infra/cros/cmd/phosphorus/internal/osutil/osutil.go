// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package osutil contains high-level utility functions for operating system
// functionality.
package osutil

import (
	"context"
	"log"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// RunResult contains information about process run via RunWithAbort.
type RunResult struct {
	// Started is true if the process was started successfully.
	Started bool
	Aborted bool
}

// RunWithAbort runs an exec.Cmd with context cancellation/aborting.
// The command will have been waited for when this function returns.
//
// This function returns an error if the command failed to start.
// This function always returns a valid RunResult, even in case of errors.
func RunWithAbort(ctx context.Context, cmd *exec.Cmd) (RunResult, error) {
	r := RunResult{}
	name := filepath.Base(cmd.Path)
	// Start the child process in its own process group.
	// This allows us to clean up the whole process tree spawned by the child
	// process by killing the process group, as long as none of the descendents
	// explicitly reset their process groups.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := cmd.Start(); err != nil {
		return r, err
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
	return r, nil
}

// killTimeout is the duration between sending SIGTERM and SIGKILL
// when a process is aborted.
const killTimeout = 6 * time.Second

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

// sigkill sends SIGKILL to the process group of a command.
//
// Killing the whole process group ensures that any descendents of the leading
// command process are also killed.
// The command must have been created in its own process group so that it has
// a process group distinct from this process.
func sigkill(cmd *exec.Cmd) {
	name := filepath.Base(cmd.Path)
	pgid := -cmd.Process.Pid

	if selfPgid, err := syscall.Getpgid(syscall.Getpid()); err != nil {
		log.Panicf("Failed to get self pgid.")
		if selfPgid == pgid {
			log.Panicf("Child process for %s has the same pgid as current process.", name)
		}
	}

	log.Printf("SIGKILLing pgid %d for %s", pgid, name)
	if err := syscall.Kill(pgid, syscall.SIGKILL); err != nil {
		// Something has gone really wrong, blow up.
		log.Panicf("Failed to SIGKILL ¯\\_(ツ)_/¯")
	}
}
