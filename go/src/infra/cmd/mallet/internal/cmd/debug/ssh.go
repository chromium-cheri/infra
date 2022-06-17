// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package debug

import (
	"context"
	"errors"
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"

	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/cros/recovery/externalssh"
)

var SSH = &subcommands.Command{
	UsageLine: "ssh",
	ShortDesc: "ssh into DUT",
	LongDesc:  `SSH into DUT.`,
	CommandRun: func() subcommands.CommandRun {
		c := &sshRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)

		c.Flags.StringVar(&c.host, "host", "", "the hostname to run the command on")
		c.Flags.StringVar(&c.cmd, "cmd", "", "the command to use")
		return c
	},
}

type sshRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	host string
	cmd  string
}

func (c *sshRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	code, err := c.innerRun(ctx, a, args, env)
	if err != nil {
		cmdlib.PrintError(a, err)
	}
	return code
}

func (c *sshRun) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) (int, error) {
	if c.host == "" {
		return 1, errors.New("need host")
	}
	if c.cmd == "" {
		return 1, errors.New("need cmd")
	}

	res := externalssh.RunExternal(c.host, c.cmd)
	fmt.Fprintf(a.GetOut(), res.GetStdout())
	fmt.Fprintf(a.GetErr(), res.GetStderr())
	return int(res.ExitCode), nil
}
