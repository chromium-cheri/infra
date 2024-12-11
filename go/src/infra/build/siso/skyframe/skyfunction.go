// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

type SkyKey interface {
	// This function should always just return impl(dc)
	skyValue(dc *DepCollector) SkyValue
}

type SkyKeyReturning[T SkyValue] interface {
	SkyKey
	impl(*DepCollector) T
}