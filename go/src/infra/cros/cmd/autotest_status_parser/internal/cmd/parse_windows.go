// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build windows

package cmd

import (
	"github.com/maruel/subcommands"
)

var Parse = &subcommands.Command{}

func (c *subcommands.CommandRunBase) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	panic("not supported on windows")
}
