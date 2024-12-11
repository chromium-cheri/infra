// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

// A skyKey is set of cacheable function parameters.
type skyKey interface {
	// This function should always just return impl(dc)
	skyValue(dc *DepCollector) skyValue
}

// A skyKeyReturning is a well-typed SkyKey.
// This is required because go doesn't support covariant return types,
// so skyValue can't return T and still match the SkyKey interface.
type skyKeyReturning[T skyValue] interface {
	skyKey
	// This is the actual implementation of your SkyFunction.
	// To call other SkyFunctions, use Execute*(dc, <SkyKey>)
	impl(dc *DepCollector) T
}
