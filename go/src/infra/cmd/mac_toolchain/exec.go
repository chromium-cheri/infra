// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"golang.org/x/net/context"
	"os"
	"os/exec"
	"strings"
)

// RunCommand runs `executable` and passes its stderr/stdout through.
func RunCommand(ctx context.Context, executable string, args ...string) error {
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// RunWithStdin runs `executable`, passes `stdin` as an input stream, and passes
// stderr/stdout through.
func RunWithStdin(ctx context.Context, stdin string, executable string, args ...string) error {
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = strings.NewReader(stdin)
	return cmd.Run()
}

// RunOutput runs `executable` and collects its output.
func RunOutput(ctx context.Context, executable string, args ...string) (out string, err error) {
	bytes, err := exec.CommandContext(ctx, executable, args...).Output()
	if err != nil {
		return
	}
	out = string(bytes)
	return
}
