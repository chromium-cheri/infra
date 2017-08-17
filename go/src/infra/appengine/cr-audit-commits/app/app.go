// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package crauditcommits implements cr-audit-commits.appspot.com services.
package crauditcommits

import (
	"infra/monitoring/client"

	"go.chromium.org/luci/appengine/gaeauth/server"
	"go.chromium.org/luci/appengine/gaemiddleware"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/router"
)

// base is the root of the middleware chain.
func base(includeCookie bool) router.MiddlewareChain {
	a := auth.Authenticator{
		Methods: []auth.Method{
			&server.OAuth2Method{Scopes: []string{server.EmailScope}},
			&server.InboundAppIDAuthMethod{},
		},
	}
	if includeCookie {
		a.Methods = append(a.Methods, server.CookieAuth)
	}
	return gaemiddleware.BaseProd().Extend(a.GetMiddleware()).Extend(prodServiceClients)
}

func prodServiceClients(ctx *router.Context, next router.Handler) {
	ctx.Context = client.WithProdClients(ctx.Context)
	next(ctx)
}

func init() {
	r := router.New()
	basemw := base(true)

	// TODO(robertocn): Disallow regular users from using these endpoints
	// Implemented in commit_scanner.go, point of entry for cron job.
	r.GET("/_cron/commitscanner", basemw, commitScanner)
	// Implemented in commit_auditor.go, executes rules and raises alerts.
	r.POST("/_async/commitauditor", basemw, commitAuditor)
}
