// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cmd implements
package cmd

import (
	"context"
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/result_flow/internal/message"
	"infra/cmd/result_flow/internal/site"
	"infra/cmdsupport/cmdlib"
)

// Publish subcommand pushes a build ID to Pub/Sub topic.
var Publish = &subcommands.Command{
	UsageLine: `publish [FLAGS...] BUILD_ID`,
	ShortDesc: "Publish a Build ID",
	LongDesc: `Publish a Build ID to assigned Pub/Sub topic.
The build ID and parent build ID if specified, is store in the message
attribute represented in string.`,
	CommandRun: func() subcommands.CommandRun {
		c := &publishRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)

		c.Flags.Int64Var(&c.bid, "build-id", 0, "The build ID to push to Pub/Sub. Required")
		c.Flags.StringVar(&c.runType, "flow-type", "", "The type of the message to push, supporting [ctp|skylab]. Required.")
		c.Flags.StringVar(&c.parent, "parent-id", "", "The parent build ID for this run. Optional.")
		return c
	},
}

type publishRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags

	bid     int64
	runType string
	parent  string
	conf    site.PubSubConfig
}

func (c *publishRun) checkBuildID() error {
	if c.bid == 0 {
		return fmt.Errorf("Build ID should not be empty")
	}
	return nil
}

func (c *publishRun) loadPubSubConfig() error {
	switch c.runType {
	case "ctp":
		c.conf = c.envFlags.Env().CTP.PubSub
	case "skylab":
		c.conf = c.envFlags.Env().Skylab.PubSub
	default:
		return fmt.Errorf("the flow type should not be empty")
	}
	return nil
}

func (c *publishRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	fmt.Fprintf(
		a.GetOut(),
		"Pushed build ID %d to projects/%s/topics/%s.\n",
		c.bid, c.conf.Project, c.conf.Topic)
	return 0
}

func (c *publishRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.checkBuildID(); err != nil {
		return err
	}
	if err := c.loadPubSubConfig(); err != nil {
		return err
	}
	ctx := context.Background()
	m, err := message.NewClient(ctx, c.conf)
	if err != nil {
		return errors.Annotate(err, "failed to create pub/sub client").Err()
	}
	if _, err := m.PushMessage(c.bid, c.parent); err != nil {
		return errors.Annotate(err, "failed to publish build ID %d", c.bid).Err()
	}
	return nil
}
