// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"

	"io/ioutil"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/api/option"

	"infra/cmd/skylab_swarming_worker/internal/flagx"
)

type publishRun struct {
	baseRun
	messageString string
	messageFile   string
	attributes    map[string]string
}

// CmdPublish describes the subcommand flags for publishing messages
var CmdPublish = &subcommands.Command{
	UsageLine: "publish -project [PROJECT] -topic [TOPIC] -creds [PATH/TO/CREDS] [OPTIONS]",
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

func (c *publishRun) Run(a subcommands.Application, args []string, env subcommands.Env) (rtCode int) {
	ctx := context.Background()
	err := c.validateCommonFlags(ctx, a, args, env)
	if err != nil {
		return 1
	}
	if c.messageFile != "" && c.messageString != "" {
		logging.Errorf(ctx, "%s: Message string and message file are incompatible.\n", a.GetName())
		return 1
	}
	var message []byte
	if c.messageFile != "" {
		message, err = ioutil.ReadFile(c.messageFile)
		if err != nil {
			return 1
			logging.Errorf(ctx, "%s: Message file %s could not be read.\n", a.GetName(), c.messageFile)
		}
	} else {
		message = []byte(c.messageString)
	}
	err = c.main(ctx, a, message)
	if err != nil {
		return 1
		logging.Errorf(ctx, "%s: Error sending message.\n", a.GetName())
	}
	return
}

func (c *publishRun) main(ctx context.Context, a subcommands.Application, message []byte) (err error) {
	client, err := CreateClient(ctx, c.project, option.WithCredentialsFile(c.credsFile))
	if err != nil {
		logging.Errorf(ctx, "Failed to create client: %v\n", err)
	}
	topic, err := createTopicIfNotExists(ctx, client, c.topic)
	if err != nil {
		logging.Errorf(ctx, "Failed to create topic: %v\n", err)
		return
	}
	if err := Publish(ctx, client, topic, message, c.attributes); err != nil {
		logging.Errorf(ctx, "Failed to publish: %v\n", err)
	}
	return
}
