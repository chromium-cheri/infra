// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package som implements HTTP server that handles requests to the backend analyzer module.
package som

import (
	"log"
	"net/http"
	"runtime"
	"time"

	"infra/appengine/sheriff-o-matic/som"

	"github.com/luci/luci-go/appengine/gaeauth/server"
	"github.com/luci/luci-go/appengine/gaemiddleware"
	"github.com/luci/luci-go/server/auth"
	"github.com/luci/luci-go/server/router"
)

// base is the root of the middleware chain.
func base() router.MiddlewareChain {
	a := auth.Authenticator{
		Methods: []auth.Method{
			&server.OAuth2Method{Scopes: []string{server.EmailScope}},
			&server.InboundAppIDAuthMethod{},
			server.CookieAuth,
		},
	}
	return gaemiddleware.BaseProd().Extend(a.GetMiddleware())
}

//// Routes.
func init() {
	r := router.New()
	basemw := base()
	gaemiddleware.InstallHandlers(r)
	r.GET("/_cron/analyze/:tree", basemw, som.GetAnalyzeHandler)

	go func() {
		for {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			log.Printf("\nAlloc = %v\nTotalAlloc = %v\nSys = %v\nNumGC = %v\n\n", m.Alloc/1024, m.TotalAlloc/1024, m.Sys/1024, m.NumGC)
			time.Sleep(5 * time.Second)
		}
	}()

	http.DefaultServeMux.Handle("/", r)
}
