// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ctr

import (
	"context"

	testapi "go.chromium.org/chromiumos/config/go/test/api"
)

// Info describes abilities of CTR service.
type Info interface {
	Stop(ctx context.Context) error
	GetContainer(ctx context.Context, req *testapi.StartTemplatedContainerRequest) (BaseContainer, error)
	GetNetwork(ctx context.Context, name string) (Network, error)
	IsUp() bool
}
