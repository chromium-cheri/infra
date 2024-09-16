// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build windows

package ccd

import (
	"github.com/maruel/subcommands"
)

type ccdOpenRun struct {
}

func (c *ccdOpenRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	panic("not supported on Windows")
}
