// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"net/http"

	"go.chromium.org/luci/appengine/gaeauth/server"
	"go.chromium.org/luci/appengine/gaemiddleware/standard"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/router"
	"google.golang.org/appengine"
)

func httpHandler(h http.Handler) router.Handler {
	return func(ctx *router.Context) {
		w := ctx.Writer
		req := ctx.Request
		if err := ctx.Context.Err(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		h.ServeHTTP(w, req)
	}
}

func httpHandlerFunc(f http.HandlerFunc) router.Handler {
	return httpHandler(http.HandlerFunc(f))
}

func main() {
	r := router.New()
	standard.InstallHandlers(r)
	middleware := standard.Base()

	mw := middleware.Extend(auth.Authenticate(server.UsersAPIAuthMethod{}), setUserCurrent())

	// This is handler to check whether ninja log can be uploaded or not
	// from depot_tools user.
	r.GET("/should-upload", mw, httpHandlerFunc(shouldUploadHandler))

	r.GET("/", mw, httpHandlerFunc(handler))

	r.GET("/compiler_proxy_log/*path", mw, httpHandler(http.StripPrefix("/compiler_proxy_log/", http.HandlerFunc(compilerProxyLogHandler))))

	// login: required
	r.GET("/file/*path", mw, httpHandler(http.StripPrefix("/file/", http.HandlerFunc(fileHandler))))

	r.GET("/ninja_log/*path", mw, httpHandler(http.StripPrefix("/ninja_log/", http.HandlerFunc(ninjaLogHandler))))

	r.GET("/ninja_log", mw, httpHandlerFunc(ninjalogForm))
	r.POST("/ninja_log", mw, httpHandlerFunc(ninjalogUpload))
	r.POST("/upload_ninja_log", mw, httpHandlerFunc(uploadNinjaLogHandler))

	// login: admin
	r.GET("/_ah/push-handlers/pubsub", mw, httpHandlerFunc(pubsubHandler))

	http.DefaultServeMux.Handle("/", r)
	appengine.Main()
}
