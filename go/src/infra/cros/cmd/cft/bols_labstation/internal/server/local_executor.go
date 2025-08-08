// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"bytes"
	"context"
	"os/exec"
	"time"
)

// LocalCommandExecutor implements the bols.CommandExecutor interface for executing
// commands on the local host.
type LocalCommandExecutor struct{}

// NewLocalCommandExecutor creates a new LocalCommandExecutor.
func NewLocalCommandExecutor() *LocalCommandExecutor {
	return &LocalCommandExecutor{}
}

// RunCommand executes a command on the local host and returns its standard output.
func (e *LocalCommandExecutor) RunCommand(ctx context.Context, timeout time.Duration, command string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, command, args...)
	result, err := cmd.CombinedOutput()
	if err != nil {
		return nil, err
	}
	return bytes.TrimSpace(result), nil
}
