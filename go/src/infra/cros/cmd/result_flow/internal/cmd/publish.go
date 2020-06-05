// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/result_flow/internal/message"
	"infra/cros/cmd/result_flow/internal/site"
)

// Publish subcommand pushes a build ID to Pub/Sub topic.
var Publish = &subcommands.Command{
	UsageLine: `publish [FLAGS...] BUILD_ID`,
	ShortDesc: "Publish a Build ID",
	LongDesc: `Publish a Build ID to assigned Pub/Sub topic.
The build ID is stored in the message attribute having "build-id" as the key, same
with Buildbucket's Pub/Sub message.`,
	CommandRun: func() subcommands.CommandRun {
		c := &publishRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)

		c.Flags.Int64Var(&c.bID, "build-id", 0, "The build ID to push to Pub/Sub. Required")
		c.Flags.StringVar(&c.runType, "flow-type", "", "The type of the message to push, supporting [ctp|skylab]. Required.")
		return c
	},
}

type publishRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags

	bID     int64
	runType string
	conf    site.PubSubConfig
}

func (c *publishRun) checkBuildID() error {
	if c.bID == 0 {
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
		return fmt.Errorf("Flow type should not be empty")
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
		c.bID, c.conf.Project, c.conf.Topic)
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
	if _, err := m.PushMessage(c.bID); err != nil {
		return errors.Annotate(err, "failed to publish build ID %d", c.bID).Err()
	}
	return nil
}
