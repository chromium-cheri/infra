// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"

	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/analytics"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/xsrf"
	"go.chromium.org/luci/server/cron"
	"go.chromium.org/luci/server/encryptedcookies"
	_ "go.chromium.org/luci/server/encryptedcookies/session/datastore"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/loginsessions"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/secrets"
	"go.chromium.org/luci/server/tq"
	_ "go.chromium.org/luci/server/tq/txn/datastore"
	"go.opentelemetry.io/otel"

	"infra/appengine/sheriff-o-matic/som/client"
	"infra/appengine/sheriff-o-matic/som/handler"
	"infra/monorail"
	monorailv3 "infra/monorailv2/api/v3/api_proto"
)

const (
	authGroup             = "sheriff-o-matic-access"
	settingsKey           = "tree"
	productionAnalyticsID = "UA-55762617-1"
	stagingAnalyticsID    = "UA-55762617-22"
	prodAppID             = "sheriff-o-matic"
)

var (
	mainPage         = template.Must(template.ParseFiles("./index.html"))
	accessDeniedPage = template.Must(template.ParseFiles("./access-denied.html"))
)

var errStatus = func(c context.Context, w http.ResponseWriter, status int, msg string) {
	logging.Errorf(c, "Status %d msg %s", status, msg)
	w.WriteHeader(status)
	w.Write([]byte(msg))
}

type Options struct {
	// IsStaging is true if this is either a local dev server or on the staging GAE server
	IsStaging bool
	// IsDevAppServer is true if this is running locally instead of on GAE
	IsDevAppServer bool
	// CloudProject is the cloud project this is running as
	CloudProject string
}

func indexPage(options *Options) func(ctx *router.Context) {
	return func(ctx *router.Context) {
		c, w, r, p := ctx.Request.Context(), ctx.Writer, ctx.Request, ctx.Request.URL.Path
		if p == "/" {
			http.Redirect(w, r, "/chromium", http.StatusFound)
			return
		}

		user := auth.CurrentIdentity(c)

		if user.Kind() == identity.Anonymous {
			url, err := auth.LoginURL(c, p)
			if err != nil {
				errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf(
					"You must login. Additionally, an error was encountered while serving this request: %s", err.Error()))
			} else {
				http.Redirect(w, r, url, http.StatusFound)
			}

			return
		}

		isGoogler, err := auth.IsMember(c, authGroup)

		if err != nil {
			errStatus(c, w, http.StatusInternalServerError, err.Error())
			return
		}

		logoutURL, err := auth.LogoutURL(c, "/")

		if err != nil {
			errStatus(c, w, http.StatusInternalServerError, err.Error())
			return
		}

		if !isGoogler {
			err = accessDeniedPage.Execute(w, map[string]interface{}{
				"Group":     authGroup,
				"LogoutURL": logoutURL,
			})
			if err != nil {
				logging.Errorf(c, "while rendering index: %s", err)
			}
			return
		}

		tok, err := xsrf.Token(c)
		if err != nil {
			logging.Errorf(c, "while getting xsrf token: %s", err)
		}

		AnalyticsID := stagingAnalyticsID
		if !options.IsStaging {
			logging.Debugf(c, "Using production GA ID for app %s", options.CloudProject)
			AnalyticsID = productionAnalyticsID
		}

		trees, err := handler.GetTrees(c)
		if err != nil {
			logging.Errorf(c, "while getting trees: %s", err)
		}

		data := map[string]interface{}{
			"User":           user.Email(),
			"LogoutUrl":      logoutURL,
			"IsDevAppServer": options.IsDevAppServer,
			"IsStaging":      options.IsStaging,
			"XsrfToken":      tok,
			"AnalyticsID":    AnalyticsID,
			"Trees":          string(trees),
		}

		err = mainPage.Execute(w, data)
		if err != nil {
			logging.Errorf(c, "while rendering index: %s", err)
		}
	}
}

func requireGoogler(c *router.Context, next router.Handler) {
	isGoogler, err := auth.IsMember(c.Request.Context(), authGroup)
	switch {
	case err != nil:
		errStatus(c.Request.Context(), c.Writer, http.StatusInternalServerError, err.Error())
	case !isGoogler:
		errStatus(c.Request.Context(), c.Writer, http.StatusForbidden, "Access denied")
	default:
		next(c)
	}
}

func noopHandler(ctx *router.Context) {}

func getXSRFToken(ctx *router.Context) {
	c, w := ctx.Request.Context(), ctx.Writer

	tok, err := xsrf.Token(c)
	if err != nil {
		logging.Errorf(c, "while getting xsrf token: %s", err)
	}

	data := map[string]string{
		"token": tok,
	}
	txt, err := json.Marshal(data)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(txt)
}

func newBugQueueHandler(c context.Context, options *Options) *handler.BugQueueHandler {
	var monorailClient monorail.MonorailClient
	if options.IsStaging {
		monorailClient = client.NewMonorail(c, "https://monorail-staging.appspot.com")
	} else {
		monorailClient = client.NewMonorail(c, "https://monorail-prod.appspot.com")
	}
	// TODO (nqmtuan): Handle error here
	monorailV3Client, _ := client.NewMonorailV3Client(c)
	bqh := &handler.BugQueueHandler{
		Monorail:               monorailClient,
		MonorailIssueClient:    monorailv3.NewIssuesPRPCClient(monorailV3Client),
		DefaultMonorailProject: "",
	}
	return bqh
}

func refreshBugQueueHandler(options *Options) func(ctx *router.Context) {
	return func(ctx *router.Context) {
		bqh := newBugQueueHandler(ctx.Request.Context(), options)
		bqh.RefreshBugQueueHandler(ctx)
	}
}

func getBugQueueHandler(options *Options) func(ctx *router.Context) {
	return func(ctx *router.Context) {
		bqh := newBugQueueHandler(ctx.Request.Context(), options)
		bqh.GetBugQueueHandler(ctx)
	}
}

func getUncachedBugsHandler(options *Options) func(ctx *router.Context) {
	return func(ctx *router.Context) {
		bqh := newBugQueueHandler(ctx.Request.Context(), options)
		bqh.GetUncachedBugsHandler(ctx)
	}
}

func newAnnotationHandler(ctx *router.Context, options *Options) *handler.AnnotationHandler {
	bqh := newBugQueueHandler(ctx.Request.Context(), options)
	// TODO (nqmtuan): Handle error here
	monorailV3Client, _ := client.NewMonorailV3Client(ctx.Request.Context())
	return &handler.AnnotationHandler{
		Bqh:                 bqh,
		MonorailIssueClient: monorailv3.NewIssuesPRPCClient(monorailV3Client),
	}
}

func refreshAnnotationsHandler(options *Options) func(ctx *router.Context) {
	return func(ctx *router.Context) {
		ah := newAnnotationHandler(ctx, options)
		ah.RefreshAnnotationsHandler(ctx)
	}
}

func getAnnotationsHandler(options *Options) func(ctx *router.Context) {
	return func(ctx *router.Context) {
		ah := newAnnotationHandler(ctx, options)
		activeKeys := map[string]interface{}{}
		activeAlerts := handler.GetAlerts(ctx, true, false)
		for _, alrt := range activeAlerts.Alerts {
			activeKeys[alrt.Key] = nil
		}
		ah.GetAnnotationsHandler(ctx, activeKeys)
	}
}

func postAnnotationsHandler(options *Options) func(ctx *router.Context) {
	return func(ctx *router.Context) {
		ah := newAnnotationHandler(ctx, options)
		ah.PostAnnotationsHandler(ctx)
	}
}

func fileBugHandler(options *Options) func(ctx *router.Context) {
	return func(ctx *router.Context) {
		ah := newAnnotationHandler(ctx, options)
		ah.FileBugHandler(ctx)
	}
}

var tracer = otel.Tracer("go.chromium.org/luci/example")

func main() {
	// Additional modules that extend the server functionality.
	modules := []module.Module{
		analytics.NewModuleFromFlags(),
		cron.NewModuleFromFlags(),
		encryptedcookies.NewModuleFromFlags(),
		gaeemulation.NewModuleFromFlags(),
		loginsessions.NewModuleFromFlags(),
		secrets.NewModuleFromFlags(),
		tq.NewModuleFromFlags(),
	}

	server.Main(nil, modules, func(srv *server.Server) error {
		// When running locally, serve static files ourself.
		if !srv.Options.Prod {
			srv.Routes.Static("/bower_components", nil, http.Dir("./bower_components"))
			srv.Routes.Static("/images", nil, http.Dir("./images"))
			srv.Routes.Static("/elements", nil, http.Dir("./elements"))
			srv.Routes.Static("/scripts", nil, http.Dir("./scripts"))
			srv.Routes.Static("/test", nil, http.Dir("./test"))
		}

		options := &Options{
			IsStaging:      !srv.Options.Prod || srv.Options.CloudProject == prodAppID,
			IsDevAppServer: !srv.Options.Prod,
			CloudProject:   srv.Options.CloudProject,
		}

		basemw := router.NewMiddlewareChain(
			auth.Authenticate(srv.CookieAuth),
		)
		protected := router.NewMiddlewareChain(
			auth.Authenticate(srv.CookieAuth),
			requireGoogler,
		)

		srv.Routes.GET("/api/v1/alerts/:tree", protected, handler.GetAlertsHandler)
		srv.Routes.GET("/api/v1/unresolved/:tree", protected, handler.GetUnresolvedAlertsHandler)
		srv.Routes.GET("/api/v1/resolved/:tree", protected, handler.GetResolvedAlertsHandler)
		srv.Routes.GET("/api/v1/xsrf_token", protected, getXSRFToken)
		srv.Routes.GET("/api/v1/annotations/:tree", protected, getAnnotationsHandler(options))
		srv.Routes.POST("/api/v1/annotations/:tree/:action", protected, postAnnotationsHandler(options))
		srv.Routes.POST("/api/v1/filebug/", protected, fileBugHandler(options))
		srv.Routes.GET("/api/v1/bugqueue/:label", protected, getBugQueueHandler(options))
		srv.Routes.GET("/api/v1/bugqueue/:label/uncached/", protected, getUncachedBugsHandler(options))
		srv.Routes.GET("/api/v1/revrange/:host/:repo", basemw, handler.GetRevRangeHandler)
		srv.Routes.GET("/api/v1/testexpectations", protected, handler.GetLayoutTestsHandler)
		srv.Routes.POST("/api/v1/testexpectation", protected, handler.PostLayoutTestExpectationChangeHandler)
		srv.Routes.GET("/logos/:tree", protected, handler.GetTreeLogoHandler)
		srv.Routes.GET("/_/autocomplete/:query", protected, handler.GetUserAutocompleteHandler)
		// Non-public endpoints.
		srv.Routes.GET("/_cron/refresh/bugqueue/:label", basemw, refreshBugQueueHandler(options))
		srv.Routes.GET("/_cron/annotations/flush_old/", basemw, handler.FlushOldAnnotationsHandler)
		srv.Routes.GET("/_cron/annotations/refresh/", basemw, refreshAnnotationsHandler(options))
		srv.Routes.GET("/_cron/alerts/flush_old/", basemw, handler.FlushOldAlertsHandler)
		srv.Routes.POST("/_/clientmon", basemw, handler.PostClientMonHandler)
		// Ingore reqeuests from builder-alerts rather than 404.
		srv.Routes.GET("/alerts", nil, noopHandler)
		srv.Routes.POST("/alerts", nil, noopHandler)

		srv.Routes.NotFound(basemw, indexPage(options))

		return nil
	})
}
