// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"flag"

	"cloud.google.com/go/pubsub"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/api/option"
)

// Receiver is a wrapper around pubsub.Subscription for testing purposes
type Receiver interface {
	Receive(context.Context, func(ctx context.Context, msg *pubsub.Message)) (err error)
}

// *pubsub.Subscription implements Receiver
var _ Receiver = &pubsub.Subscription{}

type baseRun struct {
	subcommands.CommandRunBase
	topic     string
	project   string
	credsFile string
}

func (c *baseRun) registerCommonFlags(fs *flag.FlagSet) {
	fs.StringVar(&c.topic, "topic", "", "Pubsub topic to use")
	fs.StringVar(&c.project, "project", "", "Pubsub project to use")
}

func getOrCreateTopic(ctx context.Context, c *pubsub.Client, topic string) (*pubsub.Topic, error) {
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
		return nil, errors.Annotate(err, "create topic").Err()
	}
	return t, nil
}

func getOrCreateSubscription(client *pubsub.Client, subName string, conf *pubsub.SubscriptionConfig, topic *pubsub.Topic) (*pubsub.Subscription, error) {
	ctx := context.Background()
	sub := client.Subscription(subName)
	if _, err := sub.Exists(ctx); err != nil {
		return nil, errors.Annotate(err, "check subscription").Err()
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
		return nil, errors.Annotate(err, "configure subscription").Err()
	} else {
		conf = &c
	}
	return sub, nil
}

// CreateClient creates a client in the project
func CreateClient(ctx context.Context, proj string, opts ...option.ClientOption) (*pubsub.Client, error) {
	client, err := pubsub.NewClient(ctx, proj, opts...)
	if err != nil {
		return nil, errors.Annotate(err, "create client").Err()
	}
	return client, nil
}

// Publish publishes a bytestream message to a topic with specified attributes
func Publish(ctx context.Context, topic *pubsub.Topic, msg []byte, attrs map[string]string) error {
	result := topic.Publish(ctx, &pubsub.Message{
		Data:       msg,
		Attributes: attrs,
	})
	defer topic.Stop()
	// Block until the result is returned and a server-generated
	// ID is returned for the published message.
	_, err := result.Get(ctx)
	return err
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

func bytesMapToList(m map[string][]byte) [][]byte {
	l := make([][]byte, 0, len(m))
	for _, v := range m {
		l = append(l, v)
	}
	return l
}
