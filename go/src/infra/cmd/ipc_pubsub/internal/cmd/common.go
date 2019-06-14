// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"flag"
	"fmt"
	"log"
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

func (c *baseRun) parseCommonFlags(a subcommands.Application, args []string, env subcommands.Env) error {
	if _, err := os.Stat(c.credsFile); err != nil {
		fmt.Fprintf(os.Stderr, "%s: Credential file %s does not exist.", a.GetName(), c.credsFile)
		return err
	}
	return nil
}

// CreateTopicIfNotExists checks for a topic and creates it if necessary
func CreateTopicIfNotExists(c *pubsub.Client, topic string) *pubsub.Topic {
	ctx := context.Background()

	t := c.Topic(topic)
	ok, err := t.Exists(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if ok {
		return t
	}

	t, err = c.CreateTopic(ctx, topic)
	if err != nil {
		log.Fatalf("Failed to create the topic %s: %v", topic, err)
	}
	return t
}

func CreateSubscriptionIfNotExists(client *pubsub.Client, subName string, topic *pubsub.Topic) (sub pubsub.Subscription, err error) {
	ctx := context.Background()
	sub = *client.Subscription(subName)
	var b bool
	if b, err = sub.Exists(ctx); b {
		return
	}
	if err != nil {
		fmt.Printf("Failed to create subscription: %v\n", err)
		return
	}
	fmt.Printf("Created subscription: %v\n", sub)
	return
}

func DeleteTopic(client *pubsub.Client, topic string) error {
	ctx := context.Background()
	t := client.Topic(topic)
	if err := t.Delete(ctx); err != nil {
		return err
	}
	fmt.Printf("Deleted topic: %v\n", t)
	return nil
}

// SetUpClient creates a client in the project
func SetUpClient(ctx context.Context, proj string, opts ...option.ClientOption) (client *pubsub.Client, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	client, err = pubsub.NewClient(ctx, proj, opts...)
	if err != nil {
		logging.Errorf(ctx, "Error creating pubsub client: %s", err)
	}
	return
}

// Publish publishes a bytestream message to a topic with specified attributes
func Publish(ctx context.Context, client *pubsub.Client, topic *pubsub.Topic, msg []byte, attrs map[string]string) error {
	result := topic.Publish(ctx, &pubsub.Message{
		Data:       msg,
		Attributes: attrs,
	})
	// Block until the result is returned and a server-generated
	// ID is returned for the published message.
	id, err := result.Get(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("Published a message; msg ID: %v\n", id)
	return nil
}

func Subscribe(ctx context.Context, client *pubsub.Client, topic *pubsub.Topic, subName string, conf *pubsub.SubscriptionConfig, filter map[string]string, messageCount int) (messages [][]byte, err error) {
	var mu sync.Mutex
	received := 0
	sub, err := CreateSubscriptionIfNotExists(client, subName, topic)
	if err != nil {
		log.Fatalf("Failed to create subscription %v: %v", subName, err)
		return
	}

	ctu := pubsub.SubscriptionConfigToUpdate{
		PushConfig:          &conf.PushConfig,
		AckDeadline:         conf.AckDeadline,
		RetainAckedMessages: conf.RetainAckedMessages,
		RetentionDuration:   conf.RetentionDuration,
		ExpirationPolicy:    conf.ExpirationPolicy,
		Labels:              conf.Labels,
	}
	_, _ = sub.Update(ctx, ctu)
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
		fmt.Printf("\nGot message: %q\n", string(msg.Data))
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
