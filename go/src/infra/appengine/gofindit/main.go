// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// package main implements the App Engine based HTTP server to handle request
// to GoFindit
package main

import (
	"context"
	"fmt"
	"infra/appengine/gofindit/compilefailureanalysis"
	"infra/appengine/gofindit/model"
	gfipb "infra/appengine/gofindit/proto"
	gfis "infra/appengine/gofindit/server"
	"net/http"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/encryptedcookies"

	// Store auth sessions in the datastore.
	_ "go.chromium.org/luci/server/encryptedcookies/session/datastore"

	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/secrets"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	ACCESS_GROUP = "gofindit-access"
)

func init() {
	// TODO (crbug.com/1242998): Remove when this becomes the default (~Jan 2022).
	datastore.EnableSafeGet()
}

func pageMiddlewareChain(srv *server.Server) router.MiddlewareChain {
	return router.NewMiddlewareChain(
		auth.Authenticate(srv.CookieAuth),
	)
}

func checkAPIAccess(ctx context.Context, methodName string, req proto.Message) (context.Context, error) {
	identity := string(auth.CurrentIdentity(ctx))
	permissionErr := status.Errorf(codes.PermissionDenied, "%s does not have access to method %s of GoFindit", identity, methodName)
	hasAccess, err := auth.IsMember(ctx, ACCESS_GROUP)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, permissionErr
	}
	return ctx, nil
}

func main() {
	modules := []module.Module{
		gaeemulation.NewModuleFromFlags(),
		encryptedcookies.NewModuleFromFlags(), // Required for auth sessions.
		secrets.NewModuleFromFlags(),          // Needed by encryptedcookies.
	}

	server.Main(nil, modules, func(srv *server.Server) error {
		mwc := pageMiddlewareChain(srv)

		srv.Routes.GET("/", mwc, func(c *router.Context) {
			user := auth.CurrentIdentity(c.Context)
			if user.Kind() == identity.Anonymous {
				url, err := auth.LoginURL(c.Context, c.Request.URL.RequestURI())
				if err != nil {
					http.Error(c.Writer, "Cannot get login URL", http.StatusInternalServerError)
					return
				}
				http.Redirect(c.Writer, c.Request, url, http.StatusFound)
			} else {
				hasAccess, err := auth.IsMember(c.Context, ACCESS_GROUP)
				if err != nil {
					http.Error(c.Writer, "Cannot check user authorization", http.StatusInternalServerError)
					return
				}
				if !hasAccess {
					http.Error(c.Writer, "Forbidden", http.StatusForbidden)
					return
				}
				text := fmt.Sprintf("You are logged in as %s", auth.CurrentUser(c.Context).Identity.Email())
				c.Writer.Write([]byte(text))
			}
		})

		// Installs PRPC service.
		gfipb.RegisterGoFinditServiceServer(srv.PRPC, &gfipb.DecoratedGoFinditService{
			Service: &gfis.GoFinditServer{},
			Prelude: checkAPIAccess,
		})

		srv.Routes.GET("/test", router.MiddlewareChain{}, func(c *router.Context) {
			// For testing the flow
			// TODO (nqmtuan) remove this endpoint later
			failed_build := &model.LuciFailedBuild{
				Id: 88128398584903,
				LuciBuild: model.LuciBuild{
					BuildId:     88128398584903,
					Project:     "chromium",
					Bucket:      "ci",
					Builder:     "android",
					BuildNumber: 123,
					StartTime:   clock.Now(c.Context),
					EndTime:     clock.Now(c.Context),
					CreateTime:  clock.Now(c.Context),
				},
				FailureType: model.BuildFailureType_Compile,
			}
			if e := datastore.Put(c.Context, failed_build); e != nil {
				logging.Errorf(c.Context, "Got error when saving LuciFailedBuild entity: %v", e)
				return
			}

			compile_failure := &model.CompileFailure{
				Build:         datastore.KeyForObj(c.Context, failed_build),
				OutputTargets: []string{"abc.xyx"},
				Rule:          "CXX",
				Dependencies:  []string{"dep"},
			}
			if e := datastore.Put(c.Context, compile_failure); e != nil {
				logging.Errorf(c.Context, "Got error when saving CompileFailure entity: %v", e)
				return
			}

			_, e := compilefailureanalysis.AnalyzeFailure(c.Context, compile_failure, 8821136825293440641, 8821137635157166305)
			if e != nil {
				logging.Errorf(c.Context, "Got error when analyse failure: %v", e)
				return
			}
			c.Writer.Write([]byte("Testing"))
		})

		return nil
	})
}
