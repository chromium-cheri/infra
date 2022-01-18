// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"net/http"

	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/router"
)

func main() {
	server.Main(nil, nil, func(srv *server.Server) error {
		srv.Routes.GET("/compiler_proxy_log/*path", nil, func(ctx *router.Context) {
			h := http.StripPrefix("/compiler_proxy_log/", http.HandlerFunc(compilerProxyLogHandler))
			h.ServeHTTP(ctx.Writer, ctx.Request.WithContext(ctx.Context))
		})

		srv.Routes.GET("/ninja_log/*path", nil, func(ctx *router.Context) {
			h := http.StripPrefix("/ninja_log/", http.HandlerFunc(ninjaLogHandler))
			h.ServeHTTP(ctx.Writer, ctx.Request.WithContext(ctx.Context))
		})
		srv.Routes.POST("/ninja_log/*path", nil, func(ctx *router.Context) {
			h := http.StripPrefix("/ninja_log/", http.HandlerFunc(ninjaLogHandler))
			h.ServeHTTP(ctx.Writer, ctx.Request.WithContext(ctx.Context))
		})

		srv.Routes.POST("/upload_ninja_log/*path", nil, func(ctx *router.Context) {
			h := http.StripPrefix("/upload_ninja_log/", http.HandlerFunc(uploadNinjaLogHandler))
			h.ServeHTTP(ctx.Writer, ctx.Request.WithContext(ctx.Context))
		})

		srv.Routes.POST("/_ah/push-handlers/pubsub", nil, func(ctx *router.Context) {
			uploadNinjaLogHandler(ctx.Writer, ctx.Request.WithContext(ctx.Context))
		})

		return nil
	})
}
