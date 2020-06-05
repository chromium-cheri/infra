// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package message

import (
	"context"
	"strconv"
	"testing"

	"cloud.google.com/go/pubsub"
	"cloud.google.com/go/pubsub/pstest"
	"google.golang.org/api/option"
	"google.golang.org/grpc"

	. "github.com/smartystreets/goconvey/convey"

	"infra/cros/cmd/result_flow/internal/site"
)

func TestMessage(t *testing.T) {
	mockConfig := site.PubSubConfig{
		Project:              "test-project",
		Topic:                "test-topic",
		Subscription:         "test-sub",
		MaxReceivingMessages: 50,
	}
	ctx := context.Background()
	// Start a fake server running locally.
	srv := pstest.NewServer()
	defer srv.Close()

	configurePubSubServer(ctx, mockConfig, newConnection(srv.Addr))

	c, err := NewClient(ctx, mockConfig, option.WithGRPCConn(newConnection(srv.Addr)))
	if err != nil {
		panic(err)
	}

	Convey("Given a build ID, subscriber can parse it", t, func() {
		var bID int64 = 8878576942164330944
		if _, err = c.PushMessage(bID); err != nil {
			panic(err)
		}
		msgs, err := c.PullMessages()
		if err != nil {
			panic(err)
		}
		So(len(msgs), ShouldEqual, 1)
		So(stringToInt64(msgs[0].Attributes[BuildIDKeyName]), ShouldEqual, bID)
	})
}

func stringToInt64(s string) int64 {
	i, _ := strconv.ParseInt(s, 10, 64)
	return i
}

// Create a new connection to the server without using TLS.
func newConnection(addr string) *grpc.ClientConn {
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	return conn
}

// Set the fake Topic and Subscription in the local Pub/Sub server.
func configurePubSubServer(ctx context.Context, conf site.PubSubConfig, conn *grpc.ClientConn) {
	client, err := pubsub.NewClient(ctx, conf.Project, option.WithGRPCConn(conn))
	if err != nil {
		panic(err)
	}
	defer client.Close()
	topic, err := client.CreateTopic(ctx, conf.Topic)
	if err != nil {
		panic(err)
	}
	if _, err := client.CreateSubscription(ctx, conf.Subscription, pubsub.SubscriptionConfig{Topic: topic}); err != nil {
		panic(err)
	}
}
