// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gaetesting

import (
	"context"

	"go.chromium.org/luci/appengine/gaetesting"
)

// TestingContext sets up stuff for testing cloud things.
func TestingContext() context.Context {
	return gaetesting.TestingContext()
}
