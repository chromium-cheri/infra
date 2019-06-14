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
	"time"

	"infra/cmd/ipc_pubsub/internal/cmd"

	"cloud.google.com/go/pubsub"
	"github.com/maruel/subcommands"
	"google.golang.org/api/option"
)

type subscribeRun struct {
	baseRun
	attributes   map[string]string
	messageCount int
	subName      string
	timeout      time.Duration
	outputDir    string
}

const pubSubCompatibleTimeFormat = "2006-01-02-15-04-05.000000000"

var cmdSubscribe = &subcommands.Command{
	UsageLine: "subscribe -project <project> -topic <topic> -creds <path/to/creds> -output <path/to/output/dir> <options>",
	ShortDesc: "subscribe to a filtered topic",
	CommandRun: func() subcommands.CommandRun {
		c := &subscribeRun{}
		c.registerCommonFlags(&c.Flags)
		c.Flags.Var(flagx.JSONMap(&c.attributes), "attributes", "map of attributes to filter for")
		c.Flags.IntVar(&c.messageCount, "count", 1, "number of messages to read before returning")
		c.Flags.StringVar(&c.outputDir, "output", "", "path to directory to store output")
		c.Flags.StringVar(&c.subName, "sub_name", "", "name of subscription")
		c.Flags.DurationVar(&c.timeout, "timeout", time.Hour, "timeout to stop waiting for messages")
		return c
	},
}

func (c *subscribeRun) Run(a subcommands.Application, args []string, env subcommands.Env) (rtCode int) {
	err := c.parseCommonFlags(a, args, env)
	if err != nil {
		rtCode = 1
		return
	}
	if c.outputDir == "" {
		log.Fatal("Output directory is required.")
		return 1
	}
	fi, err := os.Stat(c.outputDir)
	if err != nil || !fi.IsDir() {
		log.Fatalf("Output file %s is not a directory", c.outputDir)
		return 1
	}
	if c.messageCount < 1 {
		log.Fatal("Subscriber waiting for no messages, aborting")
		return 1
	}
	minTimeout := 10 * time.Second
	if c.timeout < minTimeout {
		fmt.Print("Wait time too low, resetting to 10s")
		c.timeout = minTimeout
	}
	if c.subName == "" {
		timestamp := time.Now().Format(pubSubCompatibleTimeFormat)
		c.subName = "subscription-" + timestamp
	}
	messages, err := c.main(a)
	if err != nil {
		rtCode = 1
	}
	for idx, msg := range messages {
		fileName := fmt.Sprintf("%s/%d", c.outputDir, idx)
		err = ioutil.WriteFile(fileName, msg, 0664)
		if err != nil {
			log.Fatalf("File %si is not writable", fileName)
			return 1
		}
	}
	return
}

func (c *subscribeRun) main(a subcommands.Application) (messages [][]byte, err error) {
	ctx := context.Background()
	client, err := cmd.SetUpClient(ctx, c.project, option.WithCredentialsFile(c.credsFile))
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	topic := cmd.CreateTopicIfNotExists(client, c.topic)
	conf := &pubsub.SubscriptionConfig{
		Topic: topic,
	}
	messages, err = cmd.Subscribe(ctx, client, topic, c.subName, conf, c.attributes, c.messageCount)
	if err != nil {
		log.Printf("Error receiving messages: %s", err)
	}
	return
}
