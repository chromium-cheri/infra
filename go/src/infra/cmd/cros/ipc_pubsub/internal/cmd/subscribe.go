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
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/api/option"
)

// Receiver is a wrapper around pubsub.Subscription for testing purposes
type Receiver interface {
	Receive(context.Context, func(ctx context.Context, msg *pubsub.Message)) (err error)
}

// *pubsub.Subscription implements Receiver
var _ Receiver = &pubsub.Subscription{}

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
		c.Flags.DurationVar(&c.timeout, "timeout", time.Hour, "timeout to stop waiting, ex. 10s, 5m, 1h30m")
		return c
	},
}

func (c *subscribeRun) validateArgs(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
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
	ctx := cli.GetContext(a, c, env)
	if err := c.validateArgs(ctx, a, args, env); err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		c.Flags.Usage()
		return 1
	}

	messages, err := c.innerRun(ctx, a)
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

func (c *subscribeRun) innerRun(ctx context.Context, a subcommands.Application) ([][]byte, error) {
	client, err := CreateClient(ctx, c.project, option.WithCredentialsFile(site.SecretsDir()+"/creds.json"))
	if err != nil {
		return nil, err
	}
	topic, err := getOrCreateTopic(ctx, client, c.topic)
	if err != nil {
		return nil, err
	}
	conf := &pubsub.SubscriptionConfig{
		Topic: topic,
	}
	sub, err := getOrCreateSubscription(ctx, client, c.subName, conf, topic)
	if err != nil {
		return nil, err
	}
	messages, err := Subscribe(ctx, sub, c.attributes, c.messageCount)
	if err != nil {
		return nil, err
	}
	return messages, nil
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
			return err
		}
	}
	return nil
}

func getOrCreateSubscription(ctx context.Context, client *pubsub.Client, subName string, conf *pubsub.SubscriptionConfig, topic *pubsub.Topic) (*pubsub.Subscription, error) {
	sub := client.Subscription(subName)
	if _, err := sub.Exists(ctx); err != nil {
		return nil, err
	}
	ctu := pubsub.SubscriptionConfigToUpdate{
		PushConfig:          &conf.PushConfig,
		AckDeadline:         conf.AckDeadline,
		RetainAckedMessages: conf.RetainAckedMessages,
		RetentionDuration:   conf.RetentionDuration,
		ExpirationPolicy:    conf.ExpirationPolicy,
		Labels:              conf.Labels,
	}
	if c, err := sub.Update(ctx, ctu); err != nil {
		return nil, err
	} else {
		conf = &c
	}
	return sub, nil
}

// Subscribe pulls messageCount bytestream messages, all of whose attributes match the provided filter, from a topic
func Subscribe(ctx context.Context, sub Receiver, filter map[string]string, messageCount int) ([][]byte, error) {
	cctx, cancel := context.WithCancel(ctx)
	defer cancel()
	storedMessages := map[string][]byte{}
	messages := make(chan *pubsub.Message)

	errs := make(chan error, 1)
	handleMessage := func(ctx context.Context, msg *pubsub.Message) {
		if msg.Attributes == nil {
			msg.Ack()
			return
		}
		for k, v := range filter {
			if msg.Attributes[k] != v {
				msg.Ack()
				return
			}
		}
		select {
		case <-ctx.Done():
			// context cancelled, noop
		case messages <- msg:
			msg.Ack()
		}
	}
	go func() {
		errs <- sub.Receive(cctx, handleMessage)
	}()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case m := <-messages:
			storedMessages[m.ID] = m.Data
			if len(storedMessages) >= messageCount {
				return bytesMapToList(storedMessages), nil
			}
		case err := <-errs:
			return nil, err
		}
	}
}
