// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gaetesting

import (
	"context"
	"flag"

	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/server/caching"
	"go.chromium.org/luci/server/secrets"
	"go.chromium.org/luci/server/secrets/testsecrets"
)

var goLogger = flag.Bool("test.gologger", false, "Enable console logging during test.")

// TestingContext sets up stuff for testing cloud things.
func TestingContext() context.Context {
	ctx := context.Background()
	ctx = secrets.Use(ctx, &testsecrets.Store{})
	ctx = caching.WithEmptyProcessCache(ctx)
	ctx = memory.Use(ctx)
	if *goLogger {
		ctx = gologger.StdConfig.Use(ctx)
	}
	return ctx
}
