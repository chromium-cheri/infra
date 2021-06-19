// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"html/template"
	"net/http"
	"time"

	"go.chromium.org/luci/appengine/gaemiddleware/standard"
	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/encryptedcookies"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/secrets"
	"go.chromium.org/luci/server/templates"

	// Using datastore for user sessions.
	_ "go.chromium.org/luci/server/encryptedcookies/session/datastore"

	dashpb "infra/appengine/dashboard/api/dashboard"
)

const authGroup = "chopsdash-access"

// prepareTemplates configures templates.Bundle used by all UI handlers.
func prepareTemplates(opts *server.Options) *templates.Bundle {
	return &templates.Bundle{
		Loader:    templates.FileSystemLoader("templates"),
		DebugMode: func(context.Context) bool { return !opts.Prod },
		FuncMap: template.FuncMap{
			"fmtDate": func(date time.Time) string {
				return date.Format("1-2-2006")
			},
		},
	}

}

func pageBase(srv *server.Server) router.MiddlewareChain {
	a := auth.Authenticator{
		Methods: []auth.Method{
			&auth.GoogleOAuth2Method{Scopes: []string{"https://www.googleapis.com/auth/userinfo.email"}},
			srv.CookieAuth,
		},
	}
	return standard.Base().Extend(a.GetMiddleware()).Extend(
		templates.WithTemplates(prepareTemplates(&srv.Options)),
	)
}

func main() {

	modules := []module.Module{
		encryptedcookies.NewModuleFromFlags(),
		secrets.NewModuleFromFlags(),
	}

	server.Main(nil, modules, func(srv *server.Server) error {
		// When running locally, serve static files ourself.
		if !srv.Options.Prod {
			srv.Routes.Static("/static", router.MiddlewareChain{}, http.Dir("./static"))
		}

		dashpb.RegisterChopsServiceStatusServer(srv.PRPC, &dashboardService{})
		dashpb.RegisterChopsAnnouncementsServer(srv.PRPC, &dashpb.DecoratedChopsAnnouncements{
			Service: &announcementsServiceImpl{},
			Prelude: announcementsPrelude,
		})
		srv.PRPC.AccessControl = prpc.AllowOriginAll
		srv.Routes.GET("/", pageBase(srv), dashboard)

		return nil
	})
}

func dashboard(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer

	loginURL, err := auth.LoginURL(c, "/")
	if err != nil {
		http.Error(w, "failed to get login URL", http.StatusInternalServerError)
		logging.Errorf(c, "failed to get login URL: %v", err)
		return
	}
	logoutURL, err := auth.LogoutURL(c, "/")
	if err != nil {
		http.Error(w, "failed to get logout URL", http.StatusInternalServerError)
		logging.Errorf(c, "failed to get logout URL: %v", err)
		return
	}

	var isTrooper bool
	var isGoogler bool
	var isAnonymous bool
	var user string
	if userIdentity := auth.CurrentIdentity(c); userIdentity == identity.AnonymousIdentity {
		isAnonymous = true
		isGoogler = false
		isTrooper = false
	} else {
		user = userIdentity.Email()
		isAnonymous = false
		isGoogler, err = auth.IsMember(c, authGroup)
		if err != nil {
			http.Error(w, "failed to determine chopsdash membership status", http.StatusInternalServerError)
			logging.Errorf(c, "failed to determine chopsdash membership status: %v", err)
			return
		}
		isTrooper, err = auth.IsMember(c, announcementGroup)
		if err != nil {
			http.Error(w, "failed to determine announcements membership status", http.StatusInternalServerError)
			logging.Errorf(c, "failed to determine announcements membership status: %v", err)
			return
		}
	}

	templates.MustRender(c, w, "pages/home.html", templates.Args{
		"IsAnoymous": isAnonymous,
		"User":       user,
		"IsGoogler":  isGoogler,
		"IsTrooper":  isTrooper,
		"LoginURL":   loginURL,
		"LogoutURL":  logoutURL,
	})
}
