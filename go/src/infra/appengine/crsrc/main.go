// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"net/http"

	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/templates"
)

const templatePath = "templates"

func handleIndex(c *router.Context) {
	templates.MustRender(
		c.Context, c.Writer, "pages/index.html", templates.Args{})
}

func main() {
	mw := router.MiddlewareChain{}
	mw = mw.Extend(templates.WithTemplates(&templates.Bundle{
		Loader:          templates.FileSystemLoader(templatePath),
		DefaultTemplate: "base",
	}))

	modules := []module.Module{
		gaeemulation.NewModuleFromFlags(),
	}
	server.Main(nil, modules, func(srv *server.Server) error {
		srv.Routes.GET("/", mw, handleIndex)
		staticMapping := map[string]string{
			"/c/*path": "chromium/chromium/src",
			"/i/*path": "chromium/infra/infra",
			"/b/*path": "chromium/chromium/tools/build",
			"/d/*path": "chromium/chromium/tools/depot_tools",
			"/o/*path": "chromiumos/chromiumos/codesearch",
			"/g/*path": "gn/gn",
			"/s/*path": "search", // special case - search
		}
		for k := range staticMapping {
			k := k
			project := staticMapping[k]
			srv.Routes.GET(k, mw, func(c *router.Context) {
				url := "https://source.chromium.org/" + project + "/"
				// path contains leading slash
				if len(c.Params.ByName("path")) > 1 {
					url += "+/main:" + c.Params.ByName("path")[1:]
				}
				if len(c.Request.URL.Query()) > 0 {
					url += "?" + c.Request.URL.RawQuery
				}

				http.Redirect(c.Writer, c.Request, url,
					http.StatusPermanentRedirect)
			})
		}
		// NotFound is used as catch-all.
		srv.Routes.NotFound(mw, func(c *router.Context) {
			url := "https://source.chromium.org/chromium/chromium/src/+/main:" +
				c.Request.URL.Path[1:]
			if len(c.Request.URL.Query()) > 0 {
				url += "?" + c.Request.URL.RawQuery
			}
			http.Redirect(c.Writer, c.Request, url,
				http.StatusPermanentRedirect)
		})
		return nil
	})
}
