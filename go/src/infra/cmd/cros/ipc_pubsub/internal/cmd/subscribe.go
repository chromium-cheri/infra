// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"infra/cmd/cros/ipc_pubsub/internal/flagx"
	"infra/cmd/cros/ipc_pubsub/internal/site"
	"io/ioutil"

	"os"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/errors"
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

// CmdSubscribe describes the subcommand flags for subscribing to messages
var CmdSubscribe = &subcommands.Command{
	UsageLine: "subscribe -project [PROJECT] -topic [TOPIC] -output [PATH/TO/OUTPUT/DIR] [OPTIONS]",
	ShortDesc: "subscribe to a filtered topic",
	CommandRun: func() subcommands.CommandRun {
		c := &subscribeRun{}
		c.registerCommonFlags(&c.Flags)
		c.Flags.Var(flagx.JSONMap(&c.attributes), "attributes", "map of attributes to filter for")
		c.Flags.IntVar(&c.messageCount, "count", 1, "number of messages to read before returning")
		c.Flags.StringVar(&c.outputDir, "output", "", "path to directory to store output, defaults to stdout")
		c.Flags.StringVar(&c.subName, "sub-name", "", "name of subscription, defaults to generating a new name")
		c.Flags.DurationVar(&c.timeout, "timeout", time.Hour, "timeout to stop waiting for messages, ex. 10s, 5m, 1h30m")
		return c
	},
}

func (c *subscribeRun) validateArgs(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	if c.outputDir != "" {
		f, err := os.Open(c.outputDir)
		if err != nil {
			return errors.Annotate(err, "failed to open file %s", c.outputDir).Err()
		}
		fi, err := f.Stat()
		if err != nil {
			return errors.Annotate(err, "failed to stat file %s", c.outputDir).Err()
		}
		if !fi.IsDir() {
			return errors.Annotate(err, "%s is not a directory or stdout", c.outputDir).Err()
		}
	}
	if c.messageCount < 1 {
		return errors.Reason("Message-count must be >0").Err()
	}
	minTimeout := 10 * time.Second
	if c.timeout < minTimeout {
		return errors.Reason("Timeout must be >= 10s").Err()
	}
	if c.subName == "" {
		timestamp := time.Now().Format(pubSubCompatibleTimeFormat)
		c.subName = "subscription-" + timestamp
	}
	return nil
}

func (c *subscribeRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := context.Background()
	if err := c.validateArgs(ctx, a, args, env); err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		c.Flags.Usage()
		return 1
	}

	messages, err := c.main(ctx, a)
	if err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		return 1
	}
	err = c.output(ctx, messages)
	if err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
	}
	return 0
}

func (c *subscribeRun) main(ctx context.Context, a subcommands.Application) ([][]byte, error) {
	client, err := CreateClient(ctx, c.project, option.WithCredentialsFile(site.SecretsDir()+"/creds.json"))
	if err != nil {
		return nil, errors.Annotate(err, "failed to create client").Err()
	}
	topic, err := getOrCreateTopic(ctx, client, c.topic)
	if err != nil {
		return nil, errors.Annotate(err, "failed to create topic").Err()
	}
	conf := &pubsub.SubscriptionConfig{
		Topic: topic,
	}
	sub, err := getOrCreateSubscription(client, c.subName, conf, topic)
	if err != nil {
		return nil, errors.Annotate(err, "create subscription").Err()
	}
	messages, err := Subscribe(ctx, sub, c.attributes, c.messageCount)
	if err != nil {
		return nil, errors.Annotate(err, "failed to receive messages").Err()
	}
	return messages, err
}

func (c *subscribeRun) output(ctx context.Context, messages [][]byte) error {
	for idx, msg := range messages {
		var fileName string
		var err error
		if c.outputDir == "" {
			fileName = "stdout"
			_, err = os.Stdout.Write(msg)
		} else {
			fileName = fmt.Sprintf("%s/%d", c.outputDir, idx)
			err = ioutil.WriteFile(fileName, msg, 0664)
		}
		if err != nil {
			return errors.Annotate(err, "failed write to file %s", fileName).Err()
		}
	}
	return nil
}
