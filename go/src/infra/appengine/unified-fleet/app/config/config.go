// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"go.chromium.org/luci/server/router"
)

// Middleware loads the service config and installs it into the context.
func Middleware(c *router.Context, next router.Handler) {
	next(c)
}
