// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"context"
	"net/http"

	"go.chromium.org/luci/server/router"
)

type contextKeyType struct{}

var contextKey = contextKeyType{}

// InjectHTTPHeaders injects HTTP request headers to the context.
func InjectHTTPHeaders(c *router.Context, next router.Handler) {
	c.Context = context.WithValue(c.Context, &contextKey, c.Request)
	next(c)
}

func getUserAgent(ctx context.Context) string {
	v := ctx.Value(&contextKey)
	if v == nil {
		return ""
	}
	return v.(*http.Request).UserAgent()
}
