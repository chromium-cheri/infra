// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	"infra/appengine/dashboard/backend"
	"net/http"
	"time"

	"github.com/luci/gae/service/info"
	"github.com/luci/luci-go/appengine/gaeauth/server"
	"github.com/luci/luci-go/appengine/gaemiddleware"
	"github.com/luci/luci-go/server/auth"
	"github.com/luci/luci-go/server/router"
	"github.com/luci/luci-go/server/templates"
)

var templateBundle = &templates.Bundle{
	Loader:    templates.FileSystemLoader("templates"),
	DebugMode: info.IsDevAppServer,
}

func pageBase() router.MiddlewareChain {
	return gaemiddleware.BaseProd().Extend(
		templates.WithTemplates(templateBundle),
		auth.Use(auth.Authenticator{server.CookieAuth}),
	)
}

func init() {
	r := router.New()
	gaemiddleware.InstallHandlers(r, pageBase())
	r.GET("/", pageBase().Extend(auth.Authenticate), dashboard)
	http.DefaultServeMux.Handle("/", r)
}

func dashboard(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer

	dates := []string{}
	for i := 0; i < 7; i++ {
		dates = append(dates, time.Now().AddDate(0, 0, -i).Format("01-02-2006"))
	}
	monorail, _ := backend.GetService(ctx, "monorail")
	services := []backend.Service{monorail}
	nonSLAServices := []backend.Service{}

	templates.MustRender(c, w, "pages/dash.tmpl", templates.Args{
		"ChopsServices":  services,
		"NonSLAServices": nonSLAServices,
		"Dates":          dates,
	})
}
