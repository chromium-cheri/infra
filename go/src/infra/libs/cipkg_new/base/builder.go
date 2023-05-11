// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package base

import (
	"context"
	"io"
	"os/exec"

	"infra/libs/cipkg_new/core"
)

type ExecutionContext struct {
	OutputDir  string
	WorkingDir string

	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer

	context.Context
}

func Execute(ctx *ExecutionContext, drv *core.Derivation) error {
	cmd := exec.CommandContext(ctx, drv.Args[0], drv.Args[1:]...)
	cmd.Path = drv.Args[0]
	cmd.Dir = ctx.WorkingDir
	cmd.Stdin = ctx.Stdin
	cmd.Stdout = ctx.Stdout
	cmd.Stderr = ctx.Stderr
	cmd.Env = append([]string{
		"out=" + ctx.OutputDir,
	}, drv.Env...)
	return cmd.Run()
}
