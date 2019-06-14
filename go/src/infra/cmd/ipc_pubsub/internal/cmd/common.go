// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"flag"
	"os"
	"sync"

	"cloud.google.com/go/pubsub"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/api/option"
)

type baseRun struct {
	subcommands.CommandRunBase
	topic     string
	project   string
	credsFile string
}

func (c *baseRun) registerCommonFlags(fs *flag.FlagSet) {
	fs.StringVar(&c.topic, "topic", "", "Pubsub topic to use")
	fs.StringVar(&c.project, "project", "", "Pubsub project to use")
	fs.StringVar(&c.credsFile, "creds", "", "Path to file for credentials")
}

func (c *baseRun) validateCommonFlags(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	if _, err := os.Stat(c.credsFile); err != nil {
		logging.Errorf(ctx, "%s: Credential file %s does not exist.\n", a.GetName(), c.credsFile)
		return err
	}
	return nil
}

func createTopicIfNotExists(ctx context.Context, c *pubsub.Client, topic string) (*pubsub.Topic, error) {
	t := c.Topic(topic)
	ok, err := t.Exists(ctx)
	if err != nil {
		return nil, err
	}
	if ok {
		return t, nil
	}

	t, err = c.CreateTopic(ctx, topic)
	if err != nil {
		logging.Errorf(ctx, "Error creating the topic %s: %v\n", topic, err)
		return nil, err
	}
	return t, nil
}

func createSubscriptionIfNotExists(client *pubsub.Client, subName string, conf *pubsub.SubscriptionConfig, topic *pubsub.Topic) (sub *pubsub.Subscription, err error) {
	ctx := context.Background()
	sub = client.Subscription(subName)
	if _, err = sub.Exists(ctx); err != nil {
		logging.Errorf(ctx, "Error checking subscription state: %v\n", err)
	}
	ctu := pubsub.SubscriptionConfigToUpdate{
		PushConfig:          &conf.PushConfig,
		AckDeadline:         conf.AckDeadline,
		RetainAckedMessages: conf.RetainAckedMessages,
		RetentionDuration:   conf.RetentionDuration,
		ExpirationPolicy:    conf.ExpirationPolicy,
		Labels:              conf.Labels,
	}
	if *conf, err = sub.Update(ctx, ctu); err != nil {
		logging.Errorf(ctx, "Error configuring subscription: %v\n", err)
	}
	return
}

// CreateClient creates a client in the project
func CreateClient(ctx context.Context, proj string, opts ...option.ClientOption) (client *pubsub.Client, err error) {
	client, err = pubsub.NewClient(ctx, proj, opts...)
	if err != nil {
		logging.Errorf(ctx, "Error creating pubsub client: %s\n", err)
	}
	return
}

// Publish publishes a bytestream message to a topic with specified attributes
func Publish(ctx context.Context, client *pubsub.Client, topic *pubsub.Topic, msg []byte, attrs map[string]string) (err error) {
	result := topic.Publish(ctx, &pubsub.Message{
		Data:       msg,
		Attributes: attrs,
	})
	defer topic.Stop()
	// Block until the result is returned and a server-generated
	// ID is returned for the published message.
	_, err = result.Get(ctx)
	return
}

// Subscribe pulls messageCount bytestream messages from a filtered topic
func Subscribe(ctx context.Context, client *pubsub.Client, topic *pubsub.Topic, subName string, conf *pubsub.SubscriptionConfig, filter map[string]string, messageCount int) (messages [][]byte, err error) {
	var mu sync.Mutex
	received := 0
	sub, err := createSubscriptionIfNotExists(client, subName, conf, topic)
	if err != nil {
		logging.Errorf(ctx, "Error creating subscription %v: %v\n", subName, err)
		return
	}

	cctx, cancel := context.WithCancel(ctx)
	messages = make([][]byte, messageCount)
	err = sub.Receive(cctx, func(ctx context.Context, msg *pubsub.Message) {
		msg.Ack()
		if msg.Attributes == nil {
			return
		}
		for k, v := range filter {
			if msg.Attributes[k] != v {
				return
			}
		}
		mu.Lock()
		defer mu.Unlock()
		messages[received] = make([]byte, len(msg.Data))
		messages[received] = msg.Data
		received++
		if received >= messageCount {
			cancel()
		}
	})
	if err != nil {
		cancel()
	}
	return
}
