// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bigquery

import (
	"context"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/option"
)

type Client interface {
	Project() string
}

func NewClient(ctx context.Context, opts ...option.ClientOption) (Client, error) {
	return bigquery.NewClient(ctx, GetProject(ctx), opts...)
}

type fakeClient struct {
	project string
}

func (c *fakeClient) Project() string {
	return c.project
}

func NewFakeClient(ctx context.Context) Client {
	return &fakeClient{
		project: GetProject(ctx),
	}
}
