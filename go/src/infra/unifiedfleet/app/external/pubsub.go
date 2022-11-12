// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package external

import (
	"context"
	"fmt"

	"cloud.google.com/go/pubsub"
)

// unique key used to store and retrieve a pubsub client.
var pubsubKey = "ufs pubsub key"

// FakePubsubClientInterface creates a mock client to be used during testing.
func FakePubsubClientInterface(ctx context.Context) context.Context {
	client, err := pubsub.NewClient(ctx, "testing-project")
	if err != nil {
		return nil
	}
	return context.WithValue(ctx, &pubsubKey, client)
}

// GetPubSub returns the client in c if it exists, or nil.
func GetPubSub(c context.Context) *pubsub.Client {
	client := c.Value(&pubsubKey)
	if client == nil {
		return nil
	}

	return client.(*pubsub.Client)
}

// USEPubSub installs a pubsub client into the context for later use.
func UsePubSub(c context.Context, projectID string) (context.Context, error) {
	// Create client for Pub/Sub publishing.
	client, err := pubsub.NewClient(c, projectID)
	if err != nil {
		return nil, fmt.Errorf("Failed to create Pub/Sub client for project %s", projectID)
	}

	return context.WithValue(c, &pubsubKey, client), nil
}
