// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package message

import (
	"context"
	"fmt"
	"infra/cmd/result_flow/internal/site"

	"cloud.google.com/go/pubsub"
)

// Client presents a message client.
type Client struct {
	ctx   context.Context
	topic *pubsub.Topic
	sub   *pubsub.Subscription
}

// NewClient sets up a new message client.
func NewClient(ctx context.Context, conf site.PubSubConfig) (*Client, error) {
	client, err := pubsub.NewClient(ctx, conf.Project)
	if err != nil {
		return nil, fmt.Errorf("pubsub.NewClient: %v", err)
	}

	s := client.Subscription(conf.Subscription)
	s.ReceiveSettings.Synchronous = true
	s.ReceiveSettings.MaxOutstandingMessages = conf.MaxReceivingMessages

	return &Client{
		ctx,
		client.Topic(conf.Topic),
		s,
	}, nil
}

// PushMessage pushes a message containing the build ID and parent uid to Cloud Pub/Sub.
// The build ID and parent build ID are stored in the message attributes, represented in
// string.
func (c *Client) PushMessage(bid int64, parentID string) (string, error) {
	res := c.topic.Publish(c.ctx, &pubsub.Message{
		Attributes: map[string]string{
			"bid":    fmt.Sprintf("%d", bid),
			"parent": parentID,
		},
	})
	return res.Get(c.ctx)
}
