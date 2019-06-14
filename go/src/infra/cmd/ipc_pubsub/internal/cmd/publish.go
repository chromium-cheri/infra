// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"lucifer/flagx"
	"os"

	"infra/cmd/ipc_pubsub/internal/cmd"

	"github.com/maruel/subcommands"
	"google.golang.org/api/option"
)

type publishRun struct {
	baseRun
	messageString string
	messageFile   string
	attributes    map[string]string
}

var cmdPublish = &subcommands.Command{
	UsageLine: "publish -project <project> -topic <topic> -creds <path/to/creds> <options>",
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
	err := c.parseCommonFlags(a, args, env)
	if err != nil {
		rtCode = 1
		return
	}
	if c.messageFile != "" && c.messageString != "" {
		fmt.Fprintf(os.Stderr, "%s: Message string and message file are incompatible.\n", a.GetName())
		rtCode = 1
	}
	var message []byte
	if c.messageFile != "" {
		message, err = ioutil.ReadFile(c.messageFile)
		if err != nil {
			rtCode = 1
			_ = message
			fmt.Fprintf(os.Stderr, "%s: Message file %s could not be read.\n", a.GetName(), c.messageFile)
			return
		}
	} else {
		message = []byte(c.messageString)
	}
	err = c.main(a, message)
	if err != nil {
		rtCode = 1
		fmt.Fprintf(os.Stderr, "%s: Error sending message.\n", a.GetName())
	}
	return
}

func (c *publishRun) main(a subcommands.Application, message []byte) (err error) {
	ctx := context.Background()
	client, err := cmd.SetUpClient(ctx, c.project, option.WithCredentialsFile(c.credsFile))
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	topic := cmd.CreateTopicIfNotExists(client, c.topic)
	if err := cmd.Publish(ctx, client, topic, message, c.attributes); err != nil {
		log.Fatalf("Failed to publish: %v", err)
	}
	return
}
