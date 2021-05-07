// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"context"

	ufsUtil "infra/unifiedfleet/app/util"

	"google.golang.org/grpc/metadata"
)

// SetupUFSContext sets up context with namespace:OS
func SetupUFSContext(ctx context.Context) context.Context {
	md := metadata.Pairs(ufsUtil.Namespace, ufsUtil.OSNamespace)
	return metadata.NewOutgoingContext(ctx, md)
}
