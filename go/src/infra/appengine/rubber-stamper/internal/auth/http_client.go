// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package auth

import (
	"context"
	"net/http"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/router"
)

var httpClientCtxKey = "infra/appengine/rubber-stamper/appengine/internal/client.http_client"
var gerritScope = "https://www.googleapis.com/auth/gerritcodereview"

// setHTTPClient sets an HTTP client in the context.
func setHTTPClient(c context.Context, hc *http.Client) context.Context {
	return context.WithValue(c, &httpClientCtxKey, hc)
}

// GetHTTPClient returns a HTTP client stored in the context.
func GetHTTPClient(c context.Context) *http.Client {
	return c.Value(&httpClientCtxKey).(*http.Client)
}

// Middleware loads an authed HTTP client into the context.
func Middleware(c *router.Context, next router.Handler) {
	tr, err := auth.GetRPCTransport(c.Context, auth.AsSelf, auth.WithScopes(gerritScope))
	if err != nil {
		logging.WithError(err).Errorf(c.Context, "Failed to get RPC transport")
	}
	hc := &http.Client{Transport: tr}
	c.Context = setHTTPClient(c.Context, hc)
	next(c)
}
