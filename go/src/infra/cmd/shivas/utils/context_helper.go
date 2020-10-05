// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"context"
	"fmt"

	"google.golang.org/grpc/metadata"
	"infra/cmd/shivas/site"
)

// namespace used as a key in metadata within context
const Namespace string = "namespace"

// SetupContext sets up context with namespace
func SetupContext(ctx context.Context, namespace string) context.Context {
	md := metadata.Pairs(Namespace, namespace)
	return metadata.NewOutgoingContext(ctx, md)
}
