// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package isolate defines an interface for interacting with isolate.
package isolate

import (
	"context"
)

// Client defines and interface used to interact with an isolate service.
type Client interface {
	Retrieve(ctx context.Context, digest string) (string, error)
}

type nullClient struct{}

func (n *nullClient) Retrieve(ctx context.Context, digest string) (string, error) {
	return "", nil
}

// NullClient is a fake implementation of Client which does nothing.
var NullClient Client = &nullClient{}
