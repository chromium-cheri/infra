// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"

	commonFlags "infra/cmd/mallet/internal/cmd/cmdlib"
	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
)

var RBE = &subcommands.Command{
	UsageLine: "rbe",
	ShortDesc: "rbe",
	CommandRun: func() subcommands.CommandRun {
		c := &rbeRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.CommonFlags.Register(&c.Flags)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.project, "project", "chromium-swarm-dev", "")
		c.Flags.StringVar(&c.pool, "pool", "", "Name for RBE worker pool.")
		return c
	},
}

type rbeRun struct {
	subcommands.CommandRunBase
	commonFlags.CommonFlags
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	project string
	pool    string
}

// Run initiates execution of local recovery.
func (c *rbeRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// innerRun executes internal logic of control.
func (c *rbeRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	return errors.New("not implemented")
}
