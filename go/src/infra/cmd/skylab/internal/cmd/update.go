// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/skylab/internal/site"
)

// Update subcommand: Update skylab tool.
var Update = &subcommands.Command{
	UsageLine: "update",
	ShortDesc: "Update skylab tool",
	LongDesc:  "Update skylab tool.",
	CommandRun: func() subcommands.CommandRun {
		c := &updateRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		return c
	},
}

type updateRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
}

func (c *updateRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		return 1
	}
	return 0
}

func (c *updateRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	p, err := os.Executable()
	if err != nil {
		return errors.Annotate(err, "failed to get executable path").Err()
	}
	p, err = filepath.EvalSymlinks(p)
	if err != nil {
		return errors.Annotate(err, "failed to get executable path").Err()
	}
	p = filepath.Dir(p)
	// TODO(ayatane): Actually detect the architecture to use.
	cmd := exec.Command("cipd", "install", "-root", p, "chromiumos/infra/skylab/linux-amd64", "latest")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
