// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"infra/cmd/ipc_pubsub/internal/flagx"

	"io/ioutil"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/api/option"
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

func (c *publishRun) validateArgs(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateCommonFlags(ctx, a, args, env); err != nil {
		return err
	}
	if c.messageFile != "" && c.messageString != "" {
		return errors.Reason("%s: Message string and message file are incompatible.\n", a.GetName()).Err()
	}
	if c.messageFile != "" {
		if _, err := ioutil.ReadFile(c.messageFile); err != nil {
			return errors.Annotate(err, "%s: Message file %s could not be read.\n", a.GetName(), c.messageFile).Err()
		}
	}
	return nil
}

func (c *publishRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := context.Background()
	if err := c.validateArgs(ctx, a, args, env); err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		c.Flags.Usage()
		return 1
	}
	var message []byte
	var err error
	if c.messageFile != "" {
		message, err = ioutil.ReadFile(c.messageFile)
		if err != nil {
			fmt.Fprintln(a.GetErr(), errors.Annotate(err, "%s: Message file %s could not be read.\n", a.GetName(), c.messageFile).Err())
		}
	} else {
		message = []byte(c.messageString)
	}

	err = c.main(ctx, a, message)
	if err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		return 1
	}
	return 0
}

func (c *publishRun) main(ctx context.Context, a subcommands.Application, message []byte) (err error) {
	client, err := CreateClient(ctx, c.project, option.WithCredentialsFile(c.credsFile))
	if err != nil {
		return errors.Annotate(err, "failed to create client").Err()
	}
	topic, err := getOrCreateTopic(ctx, client, c.topic)
	if err != nil {
		return errors.Annotate(err, "failed to create topic").Err()
	}
	if err := Publish(ctx, client, topic, message, c.attributes); err != nil {
		return errors.Annotate(err, "failed to publish").Err()
	}
	return nil
}
