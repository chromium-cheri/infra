// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"context"
	"fmt"

	"cloud.google.com/go/pubsub"
)

// TODO (azrahman:atp): add the staging and prod project ids here
const (
	ATP_SWITCHER_PROJECT_ID              = "google.com:atp-switcher-alpha"
	ATP_SWITCHER_TEST_JOB_EVENT_TOPIC_ID = "test_job_event"
)

// PublishToTestJobEventPubSub publishes provided test job event msg to ATP pubsub
func PublishToTestJobEventPubSub(ctx context.Context, msg *TestJobEventMessage) error {
	if msg == nil {
		return fmt.Errorf("Cannot publish empty msg")
	}

	msgBytes, err := msg.MarshalJSON()
	if err != nil {
		return fmt.Errorf("Failed to marshal json: %v", err)
	}

	return PublishToPubSub(ctx, msgBytes, ATP_SWITCHER_PROJECT_ID, ATP_SWITCHER_TEST_JOB_EVENT_TOPIC_ID)
}

// PublishToPubSub publishes provided input to provided project and topic pub/sub
func PublishToPubSub(ctx context.Context, msgBytes []byte, projectID string, topicID string) error {
	// Create client
	client, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		return fmt.Errorf("Failed to create client for %s: %v", projectID, err)
	}
	defer client.Close()

	// Publish
	t := client.Topic(topicID)
	result := t.Publish(ctx, &pubsub.Message{
		Data: msgBytes,
	})

	// Block until the result is returned and a server-generated
	// ID is returned for the published message.
	id, err := result.Get(ctx)
	if err != nil {
		return fmt.Errorf("Err while publishing to %s pub/sub: %v", topicID, err)
	}
	fmt.Printf("Published a message to %s with ID: %s\n", topicID, id)
	return nil
}
