// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"golang.org/x/net/context"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Cmd abstracts exec.Cmd into a mockable interface, for testing.
type Cmd interface {
	Output() ([]byte, error)
	Run() error
	SetStdin(io.Reader)
	SetStdout(*os.File)
	SetStderr(*os.File)
	CommandContext(ctx context.Context, executable string, args ...string) Cmd
}

// RealCmd wraps exec.Cmd to implement Cmd.
type RealCmd struct {
	exec.Cmd
}

// SetStdin implements Cmd.
func (c *RealCmd) SetStdin(f io.Reader) {
	c.Stdin = f
}

// SetStdout implements Cmd.
func (c *RealCmd) SetStdout(f *os.File) {
	c.Stdout = f
}

// SetStderr implements Cmd.
func (c *RealCmd) SetStderr(f *os.File) {
	c.Stderr = f
}

// CommandContext implements Cmd.
func (*RealCmd) CommandContext(ctx context.Context, executable string, args ...string) Cmd {
	var c RealCmd
	c.Cmd = *exec.CommandContext(ctx, executable, args...)
	return &c
}

var _ Cmd = &RealCmd{}

type cmdKeyType string

const cmdKey cmdKeyType = "cmdKey"

func useRealCmd(ctx context.Context) context.Context {
	return context.WithValue(ctx, cmdKey, &RealCmd{})
}

// CommandContext pulls a mockable version of exec.CommandContext from ctx.
func CommandContext(ctx context.Context, executable string, args ...string) Cmd {
	cmd, ok := ctx.Value(cmdKey).(Cmd)
	if !ok {
		cmd = &RealCmd{}
	}
	return cmd.CommandContext(ctx, executable, args...)
}

// RunCommand runs `executable` and passes its stderr/stdout through.
func RunCommand(ctx context.Context, executable string, args ...string) error {

	cmd := CommandContext(ctx, executable, args...)
	cmd.SetStdout(os.Stdout)
	cmd.SetStderr(os.Stderr)
	return cmd.Run()
}

// RunWithStdin runs `executable`, passes `stdin` as an input stream, and passes
// stderr/stdout through.
func RunWithStdin(ctx context.Context, stdin string, executable string, args ...string) error {
	cmd := CommandContext(ctx, executable, args...)
	cmd.SetStdout(os.Stdout)
	cmd.SetStderr(os.Stderr)
	cmd.SetStdin(strings.NewReader(stdin))
	return cmd.Run()
}

// RunOutput runs `executable` and collects its output.
func RunOutput(ctx context.Context, executable string, args ...string) (out string, err error) {
	bytes, err := CommandContext(ctx, executable, args...).Output()
	if err != nil {
		return
	}
	out = string(bytes)
	return
}
