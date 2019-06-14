// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"

	"os"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/api/option"

	"infra/cmd/skylab_swarming_worker/internal/flagx"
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

// CmdSubscribe describes the subcommand flags for subscribing to  messages
var CmdSubscribe = &subcommands.Command{
	UsageLine: "subscribe -project [PROJECT] -topic [TOPIC] -creds [PATH/TO/CREDS] -output [PATH/TO/OUTPUT/DIR] [OPTIONS]",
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

func (c *subscribeRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := context.Background()
	err := c.validateCommonFlags(ctx, a, args, env)
	if err != nil {
		return 1
	}
	var f *os.File
	if c.outputDir == "" {
		f = os.Stdout
	} else {
		f, err := os.Open(c.outputDir)
		if err != nil {
			logging.Errorf(ctx, "Error opening file %s: %v\n", c.outputDir, err)
		}
		fi, err := f.Stat()
		if err != nil {
			logging.Errorf(ctx, "Error stating file %s: %v\n", c.outputDir, err)
		}
		if !fi.IsDir() {
			logging.Errorf(ctx, "Output file %s is not a directory or stdout\n", c.outputDir)
			return 1
		}
	}
	if c.messageCount < 1 {
		logging.Errorf(ctx, "Subscriber waiting for no messages, aborting\n")
		return 1
	}
	minTimeout := 10 * time.Second
	if c.timeout < minTimeout {

		logging.Errorf(ctx, "Wait time too low, resetting to 10s\n")
		c.timeout = minTimeout
	}
	if c.subName == "" {
		timestamp := time.Now().Format(pubSubCompatibleTimeFormat)
		c.subName = "subscription-" + timestamp
	}
	messages, err := c.main(ctx, a)
	if err != nil {
		return 1
	}
	for idx, msg := range messages {
		var fileName string
		if f == os.Stdout {
			fileName = "stdout"
			_, err = f.Write(msg)
		} else {
			fileName = fmt.Sprintf("%s/%d", c.outputDir, idx)
			err = ioutil.WriteFile(fileName, msg, 0664)
		}
		if err != nil {
			logging.Errorf(ctx, "Error writing to file %s: %v \n", fileName, err)
			return 1
		}
	}
	return 0
}

func (c *subscribeRun) main(ctx context.Context, a subcommands.Application) (messages [][]byte, err error) {
	client, err := CreateClient(ctx, c.project, option.WithCredentialsFile(c.credsFile))
	if err != nil {
		logging.Errorf(ctx, "Failed to create client: %v", err)
	}
	topic, err := createTopicIfNotExists(ctx, client, c.topic)
	if err != nil {
		logging.Errorf(ctx, "Failed to create topic: %v", err)
		return
	}
	conf := &pubsub.SubscriptionConfig{
		Topic: topic,
	}
	messages, err = Subscribe(ctx, client, topic, c.subName, conf, c.attributes, c.messageCount)
	if err != nil {
		log.Printf("Error receiving messages: %s", err)
	}
	return
}
