// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package message

import (
	"context"
	"fmt"
	"strconv"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/result_flow"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	pubsub "cloud.google.com/go/pubsub/apiv1"
	"google.golang.org/api/option"
	pubsubpb "google.golang.org/genproto/googleapis/pubsub/v1"
)

const (
	// BuildIDKeyName is the key name to store Build ID in message attributes.
	BuildIDKeyName = "build_id"
	// DefaultMaxReceivingMessage is default max message a single flow could handle.
	DefaultMaxReceivingMessage = 15
)

// PublishBuildID publishes a Build ID to PubSub.
func PublishBuildID(ctx context.Context, bID int64, conf *result_flow.PubSubConfig, opts ...option.ClientOption) error {
	c, err := pubsub.NewPublisherClient(ctx, opts...)
	if err != nil {
		return fmt.Errorf("failed to create publisher client: %v", err)
	}

	_, err = c.Publish(ctx, &pubsubpb.PublishRequest{
		Topic: fmt.Sprintf("projects/%s/topics/%s", conf.Project, conf.Topic),
		Messages: []*pubsubpb.PubsubMessage{
			genPublishRequest(bID),
		},
	})
	return err
}

func genPublishRequest(bID int64) *pubsubpb.PubsubMessage {
	return &pubsubpb.PubsubMessage{
		Attributes: map[string]string{
			BuildIDKeyName: fmt.Sprintf("%d", bID),
		},
	}
}

// Client presents a messageClient.
type Client interface {
	PullMessages() ([]*pubsubpb.ReceivedMessage, error)
	AckMessages([]*pubsubpb.ReceivedMessage) error
	Close() error
}

type messageClient struct {
	c            *pubsub.SubscriberClient
	ctx          context.Context
	subscription string
	maxMessages  int32
}

// NewClient creates a messageClient for PubSub subscriber.
func NewClient(c context.Context, conf *result_flow.PubSubConfig, opts ...option.ClientOption) (Client, error) {
	client, err := pubsub.NewSubscriberClient(c, opts...)
	if err != nil {
		return nil, err
	}
	maxMessages := conf.GetMaxReceivingMessages()
	if maxMessages == 0 {
		maxMessages = int32(DefaultMaxReceivingMessage)
	}
	return &messageClient{
		c:            client,
		ctx:          c,
		subscription: fmt.Sprintf("projects/%s/subscriptions/%s", conf.Project, conf.Subscription),
		maxMessages:  maxMessages,
	}, nil
}

// PullMessages fetches messages from Pub/Sub.
func (m *messageClient) PullMessages() ([]*pubsubpb.ReceivedMessage, error) {
	req := pubsubpb.PullRequest{
		Subscription: m.subscription,
		MaxMessages:  m.maxMessages,
	}
	res, err := m.c.Pull(m.ctx, &req)
	if err != nil {
		return nil, errors.Annotate(err, "failed to pull messages").Err()
	}
	return res.ReceivedMessages, nil
}

// AckMessages acknowledges a list of messages.
func (m *messageClient) AckMessages(msgs []*pubsubpb.ReceivedMessage) error {
	if len(msgs) == 0 {
		return nil
	}
	AckIDs := make([]string, len(msgs))
	for i, msg := range msgs {
		AckIDs[i] = msg.AckId
	}
	return m.c.Acknowledge(m.ctx, &pubsubpb.AcknowledgeRequest{
		Subscription: m.subscription,
		AckIds:       AckIDs,
	})
}

// Close terminates the subscriber client.
func (m *messageClient) Close() error {
	return m.c.Close()
}

// ToBuildIDs parses build ID from the message.
func ToBuildIDs(ctx context.Context, msgs []*pubsubpb.ReceivedMessage) []int64 {
	bIDs := make([]int64, len(msgs))
	for i, msg := range msgs {
		bID, err := strconv.ParseInt(msg.Message.Attributes[BuildIDKeyName], 10, 64)
		if err != nil || bID == 0 {
			logging.Errorf(ctx, "Failed to parse build ID from: %s", msg.Message.Attributes[BuildIDKeyName])
			continue
		}
		bIDs[i] = bID
	}
	return bIDs
}
