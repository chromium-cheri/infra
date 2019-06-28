// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package isolate implements a client for retrieving content from an isolate
// server.
package isolate

import (
	"context"
	"net/http"

	isolate_api "go.chromium.org/luci/common/api/isolate/isolateservice/v1"
	"go.chromium.org/luci/common/errors"
)

// Client is an isolate client for retrieving content.
type Client struct {
	IsolateServer *isolate_api.Service
}

// New creates a new Client.
func New(ctx context.Context, h *http.Client, server string) (*Client, error) {
	service, err := isolate_api.New(h)
	if err != nil {
		return nil, errors.Annotate(err, "create isolate client").Err()
	}

	// TODO(akeshet): ../swarming.go has the following code:
	// const swarmingAPISuffix = "_ah/api/swarming/v1/"
    // ...
	// s.BasePath = server + swarmingAPISuffix
	//
	// Determine if similar BasePath munging is required for isolate service.

	return &Client{service}, nil
}

// Retrieve retrieves content for the given digest.
func (c *Client) Retrieve(ctx context.Context, digest string) (string, error) {
	req := &isolate_api.HandlersEndpointsV1RetrieveRequest{
		// TODO(akeshet): Determine if other arguments are also required.
		Digest: digest,
	}
	// TODO(akeshet): Add retries for transiet failures, as in ../swarming.go
	resp, err := c.IsolateServer.Retrieve(req).Context(ctx).Do()
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}