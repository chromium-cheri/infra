// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package message

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/pubsub"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/cros/cmd/result_flow/internal/site"
)

// BuildIDKeyName is the key name to store Build ID in message attributes.
const BuildIDKeyName = "build_id"

// Client presents a high level message interface.
type Client interface {
	PushMessage(bid int64) (string, error)
	PullMessages() ([]*pubsub.Message, error)
}

type client struct {
	ctx   context.Context
	topic *pubsub.Topic
	sub   *pubsub.Subscription
}

// NewClient sets up a new message client.
func NewClient(ctx context.Context, conf site.PubSubConfig, opts ...option.ClientOption) (Client, error) {
	pclient, err := pubsub.NewClient(ctx, conf.Project, opts...)
	if err != nil {
		return nil, fmt.Errorf("pubsub.NewClient: %v", err)
	}

	s := pclient.Subscription(conf.Subscription)
	s.ReceiveSettings.Synchronous = true
	s.ReceiveSettings.MaxOutstandingMessages = conf.MaxReceivingMessages

	return &client{
		ctx,
		pclient.Topic(conf.Topic),
		s,
	}, nil
}

// PushMessage pushes a message containing the build ID to Cloud Pub/Sub,
// which are stored in the message attributes, represented as string.
func (c *client) PushMessage(bid int64) (string, error) {
	res := c.topic.Publish(c.ctx, &pubsub.Message{
		// Store the build ID as same as Buildbucket, so the subscriber can
		// use same method to consume the messages.
		Attributes: map[string]string{
			BuildIDKeyName: fmt.Sprintf("%d", bid),
		},
	})
	return res.Get(c.ctx)
}

// PullMessages catches messages from the specified subscription.
func (c *client) PullMessages() ([]*pubsub.Message, error) {
	received := make([]*pubsub.Message, 0, c.sub.ReceiveSettings.MaxOutstandingMessages)
	// Receive messages for 5 seconds.
	cctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := c.sub.Receive(cctx, func(cctx context.Context, msg *pubsub.Message) {
		received = append(received, msg)
	})
	if err != nil && status.Code(err) != codes.Canceled {
		return nil, errors.Annotate(err, "failed to pull messages from pub/sub").Err()
	}
	return received, nil
}
