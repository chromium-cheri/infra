// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"net/http"

	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/config/server/cfgmodule"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/cron"
	"go.chromium.org/luci/server/encryptedcookies"
	_ "go.chromium.org/luci/server/encryptedcookies/session/datastore"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/secrets"
	spanmodule "go.chromium.org/luci/server/span"
	"go.chromium.org/luci/server/tq"

	"infra/appengine/weetbix/app"
	"infra/appengine/weetbix/internal/admin"
	adminpb "infra/appengine/weetbix/internal/admin/proto"
	"infra/appengine/weetbix/internal/analyzedtestvariants"
	"infra/appengine/weetbix/internal/bugs/updater"
	"infra/appengine/weetbix/internal/clustering/reclustering/orchestrator"
	"infra/appengine/weetbix/internal/config"
	"infra/appengine/weetbix/internal/metrics"
	"infra/appengine/weetbix/internal/services/reclustering"
	"infra/appengine/weetbix/internal/services/resultcollector"
	"infra/appengine/weetbix/internal/services/resultingester"
	"infra/appengine/weetbix/internal/services/testvariantbqexporter"
	"infra/appengine/weetbix/internal/services/testvariantupdator"
	"infra/appengine/weetbix/internal/services/testverdictingester"
	weetbixpb "infra/appengine/weetbix/proto/v1"
	"infra/appengine/weetbix/rpc"
	"infra/appengine/weetbix/server/handlers"
)

// AuthGroup is the name of the LUCI Auth group that controls whether the user
// should have access to Weetbix.
const AuthGroup = "weetbix-access"

func Modules() []module.Module {
	return []module.Module{
		cfgmodule.NewModuleFromFlags(),
		cron.NewModuleFromFlags(),
		encryptedcookies.NewModuleFromFlags(), // Required for auth sessions.
		gaeemulation.NewModuleFromFlags(),     // Needed by cfgmodule.
		secrets.NewModuleFromFlags(),          // Needed by encryptedcookies.
		spanmodule.NewModuleFromFlags(),
		tq.NewModuleFromFlags(),
	}
}

// requireAPIAuth is middleware that checks the user is logged-in before
// handling a request.
func requireAPIAuth(ctx *router.Context, next router.Handler) {
	user := auth.CurrentIdentity(ctx.Context)
	if user.Kind() == identity.Anonymous {
		// User is not logged in.
		http.Error(ctx.Writer, "Not logged in.", http.StatusUnauthorized)
		return
	}

	isAuthorised, err := auth.IsMember(ctx.Context, AuthGroup)
	switch {
	case err != nil:
		logging.Errorf(ctx.Context, "Checking Auth Membership: %s", err.Error())
		http.Error(ctx.Writer, "Internal server error while checking authorisation.", http.StatusInternalServerError)
	case !isAuthorised:
		http.Error(ctx.Writer, "Access denied.", http.StatusForbidden)
	default:
		next(ctx)
	}
}

func apiBase(srv *server.Server) router.MiddlewareChain {
	return router.NewMiddlewareChain(
		auth.Authenticate(srv.CookieAuth),
		requireAPIAuth,
	)
}

// ServerMain implements common elements of the LUCI Server main.
// For simplicity, except for serving UI (which requires deployment of
// additional files and will be handled by default service only),
// all pRPCs, Cloud Tasks, Pub/Sub handlers, cron job handlers will be
// handled by all Weetbix services.
// dispatch.yaml will control the routing of requests.
func ServerMain(srv *server.Server) error {
	mw := apiBase(srv)
	handlers := handlers.NewHandlers(srv.Options.CloudProject)
	handlers.RegisterRoutes(srv.Routes, mw)

	// Register pPRC servers.
	srv.PRPC.AccessControl = prpc.AllowOriginAll
	srv.PRPC.Authenticator = &auth.Authenticator{
		Methods: []auth.Method{
			&auth.GoogleOAuth2Method{
				Scopes: []string{"https://www.googleapis.com/auth/userinfo.email"},
			},
		},
	}
	// TODO(crbug/1082369): Remove this workaround once field masks can be decoded.
	srv.PRPC.HackFixFieldMasksForJSON = true

	weetbixpb.RegisterClustersServer(srv.PRPC, rpc.NewClustersServer())
	weetbixpb.RegisterRulesServer(srv.PRPC, rpc.NewRulesSever())
	weetbixpb.RegisterProjectsServer(srv.PRPC, rpc.NewProjectsServer())
	weetbixpb.RegisterInitDataGeneratorServer(srv.PRPC, rpc.NewInitDataGeneratorServer())
	adminpb.RegisterAdminServer(srv.PRPC, admin.CreateServer())

	// GAE crons.
	updater := updater.NewHandler(srv.Options.CloudProject, srv.Options.Prod)
	cron.RegisterHandler("read-config", config.Update)
	cron.RegisterHandler("update-analysis-and-bugs", updater.CronHandler)
	cron.RegisterHandler("export-test-variants", testvariantbqexporter.ScheduleTasks)
	cron.RegisterHandler("purge-test-variants", analyzedtestvariants.Purge)
	cron.RegisterHandler("reclustering", orchestrator.CronHandler)
	cron.RegisterHandler("global-metrics", metrics.GlobalMetrics)

	// Pub/Sub subscription endpoints.
	srv.Routes.POST("/_ah/push-handlers/buildbucket", nil, app.BuildbucketPubSubHandler)
	srv.Routes.POST("/_ah/push-handlers/cvrun", nil, app.CVRunPubSubHandler)

	// Register task queue tasks.
	if err := reclustering.RegisterTaskHandler(srv); err != nil {
		return errors.Annotate(err, "register reclustering").Err()
	}
	if err := resultingester.RegisterTaskHandler(srv); err != nil {
		return errors.Annotate(err, "register result ingester").Err()
	}
	resultcollector.RegisterTaskClass()
	testvariantbqexporter.RegisterTaskClass()
	testvariantupdator.RegisterTaskClass()
	testverdictingester.RegisterTaskClass()
	return nil
}
