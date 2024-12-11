// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

import "context"

// A SkyKey is set of cacheable function parameters.
type SkyKey interface {
	// This function should always just return impl(ctx, dc)
	skyValue(ctx context.Context, dc *DepCollector) SkyValue
}

// A SkyKeyReturning is a well-typed SkyKey.
// This is required because go doesn't support covariant return types,
// so skyValue can't return T and still match the SkyKey interface.
type SkyKeyReturning[T SkyValue] interface {
	SkyKey
	// This is the actual implementation of your SkyFunction.
	// To call other SkyFunctions, use Execute*(ctx, dc, <SkyKey>)
	impl(ctx context.Context, dc *DepCollector) T
}
