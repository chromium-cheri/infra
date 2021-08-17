// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logger

import "testing"

// TestNewMetricSink verifies that creating a new metric sink
// works when given only a logger.
// If this test compiles, it ensures that all of the required methods are implemented.
func TestNewMetricSink(t *testing.T) {
	t.Parallel()
	_ = NewMetricSink(NewLogger())
}
