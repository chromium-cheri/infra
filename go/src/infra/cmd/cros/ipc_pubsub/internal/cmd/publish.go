// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"infra/cmd/cros/ipc_pubsub/internal/flagx"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
)

type publishRun struct {
	baseRun
	messageString string
	messageFile   string
	attributes    map[string]string
}

// CmdPublish describes the subcommand flags for publishing messages
var CmdPublish = &subcommands.Command{
	UsageLine: "publish -project [PROJECT] -topic [TOPIC] [OPTIONS]",
	ShortDesc: "publish a message to a topic",
	CommandRun: func() subcommands.CommandRun {
		c := &publishRun{}
		c.registerCommonFlags(&c.Flags)
		c.Flags.StringVar(&c.messageFile, "file", "", "path to file to send as message")
		c.Flags.StringVar(&c.messageString, "message", "", "text string to send as message")
		c.Flags.Var(flagx.JSONMap(&c.attributes), "attributes", "map of attributes to add to the message")
		return c
	},
}

func (c *publishRun) validateArgs(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	if c.messageFile != "" && c.messageString != "" {
		return errors.Reason("%s: Message string and message file are incompatible.\n", a.GetName()).Err()
	}
	return nil
}

func (c *publishRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	if err := c.validateArgs(ctx, a, args, env); err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		c.Flags.Usage()
		return 1
	}
	return 0
}
