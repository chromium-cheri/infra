// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	"golang.org/x/net/context"

	"google.golang.org/api/googleapi"
	"google.golang.org/api/pubsub/v1"
	"google.golang.org/appengine"

	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/auth"
)

// PubSub defines the interface to the pubsub server.
//
// The interface is tuned to the needs of Tricium.
type PubSub interface {
	// Setup adds the provided pubsub topic and subscription.
	//
	// Hostname is appended to the provided topic and subscription if called from
	// a dev app server. The added topic and subscription is returned.
	//
	// Already existing topics or subscriptions are left as is.
	Setup(c context.Context, topic, sub string) (string, string, error)

	// Pull pulls one pubsub message using the given subscription.
	Pull(c context.Context, sub string) (*pubsub.PubsubMessage, error)
}

// PubsubServer implements the PubSub interface.
var PubsubServer pubsubServer

type pubsubServer struct {
}

// Setup implements the PubSub interface.
func (pubsubServer) Setup(c context.Context, topic, sub string) (string, string, error) {
	pushURL := "" // "" results in a pull subscription
	if appengine.IsDevAppServer() {
		hostname, err := os.Hostname()
		if err != nil {
			hostname = "localhost"
		}
		topic = topic + "-" + hostname
		sub = sub + "-" + hostname
	} else {
		pushURL = appengine.AppID(c) + ".appspot.com/_ah/push-handlers/notify"
	}
	transport, err := auth.GetRPCTransport(c, auth.AsSelf, auth.WithScopes(pubsub.PubsubScope))
	if err != nil {
		return "", "", fmt.Errorf("failed to create HTTP transport: %v", err)
	}
	service, err := pubsub.New(&http.Client{Transport: transport})
	if err != nil {
		return "", "", fmt.Errorf("failed to create HTTP client: %v", err)
	}
	// Create the topic. Ignore HTTP 409 (it means the topic already exists).
	_, err = service.Projects.Topics.Create(topic, &pubsub.Topic{}).Context(c).Do()
	if err != nil && !isHTTP409(err) {
		return "", "", fmt.Errorf("failed to check topic: %v", err)
	}
	// Create the subscription to this topic. Ignore HTTP 409 (means the subscription already exists).
	_, err = service.Projects.Subscriptions.Create(sub, &pubsub.Subscription{
		Topic:              topic,
		AckDeadlineSeconds: 70, // GAE request timeout plus some spare time
		PushConfig: &pubsub.PushConfig{
			PushEndpoint: pushURL, // if "", the subscription will be pull based
		},
	}).Context(c).Do()
	if err != nil && !isHTTP409(err) {
		return "", "", fmt.Errorf("failed to check subscription: %v", err)
	}
	return topic, sub, nil
}

// Pull implements the PubSub interface.
func (pubsubServer) Pull(c context.Context, sub string) (*pubsub.PubsubMessage, error) {
	transport, err := auth.GetRPCTransport(c, auth.AsSelf, auth.WithScopes(pubsub.PubsubScope))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP transport: %v", err)
	}
	service, err := pubsub.New(&http.Client{Transport: transport})
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP client: %v", err)
	}
	// Pull one message
	resp, err := service.Projects.Subscriptions.Pull(sub, &pubsub.PullRequest{
		ReturnImmediately: true,
		MaxMessages:       1,
	}).Context(c).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to pull pubsub message: %v", err)
	}
	var msg *pubsub.PubsubMessage
	var ack func()
	switch len(resp.ReceivedMessages) {
	case 0:
		// Found no pubsub message.
		return nil, nil
	case 1:
		ackID := resp.ReceivedMessages[0].AckId
		ack = func() {
			_, err := service.Projects.Subscriptions.Acknowledge(sub, &pubsub.AcknowledgeRequest{
				AckIds: []string{ackID},
			}).Context(c).Do()
			if err != nil {
				logging.WithError(err).Errorf(c, "failed to acknowledge PubSub message")
				return
			}
		}
		// Pulled one pubsub message
		msg = resp.ReceivedMessages[0].Message
	default:
		panic(errors.New("received more than one message from PubSub while asking for only one"))
	}
	ack()
	return msg, nil
}

func isHTTP409(err error) bool {
	apiErr, _ := err.(*googleapi.Error)
	return apiErr != nil && apiErr.Code == 409
}

// MockPubSub mocks the PubSub interface for testing.
type MockPubSub struct {
}

// Setup is a mock function for the PubSub interface.
//
// For any testing actually using the return value, create a new mock.
func (*MockPubSub) Setup(c context.Context, topic, sub string) (string, string, error) {
	return "mockmockmock", "mockmockmock", nil
}

// Pull is a mock function for the PubSub interface.
//
// For any testing actually using the return value, create a new mock.
func (*MockPubSub) Pull(c context.Context, sub string) (*pubsub.PubsubMessage, error) {
	return nil, nil
}
