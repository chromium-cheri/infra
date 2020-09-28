// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"html/template"
	"net/http"
	//"os"
	//"strconv"
	"flag"
	"time"

	cloudtasksmodule "infra/libs/grpcclient/cloudtasks"
	"cloud.google.com/go/compute/metadata"
	cloudtasks "cloud.google.com/go/cloudtasks/apiv2"
	taskspb "google.golang.org/genproto/googleapis/cloud/tasks/v2"

	"go.chromium.org/luci/server"

	//"go.chromium.org/gae/service/info"
	//"go.chromium.org/luci/appengine/gaeauth/server"
	//"go.chromium.org/luci/appengine/gaemiddleware"
	"go.chromium.org/luci/config/server/cfgmodule"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"

	//"go.chromium.org/luci/appengine/gaemiddleware/standard"
	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/common/logging"
	//"go.chromium.org/luci/grpc/discovery"
	//"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/iap"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/templates"
	"golang.org/x/net/context"
	//"google.golang.org/api/idtoken"
	//"google.golang.org/appengine"

)

// TODO:
// - modify this to request additional oauth scopes, e.g. profile name/photo from gmail, something else from chops-managed servicesa
//   - generate three-legged auth url, including the extra scopes
//   - what does this get us, rather than just handling all of the oauth stuff through non-iap methods?
//     - UX: user is already logged into e.g. gmail. visits myservice.chromium.org for the first time. sees an interstitial login
//       screen with "choose your account" selection, and chooses their gmail user. Now the app greets them as user@gmail.com,
//       but no photo or nickname. There's a link that says "authorize this app to access your profile...", user clicks it.
//       That takes them to ...?
//   - For SPA app developers who already use web client oauth connect/OIDC (gapi etc) libraries, why would they bother with IAP?
//     - They already use oauth to delegate authentication to google
// - CORS demo
//
// Getting user profile photo: https://stackoverflow.com/questions/54541719/how-can-i-get-a-users-google-account-photo-using-iap-and-the-people-api-nodej
//
const authGroup = "chopsdash-access"

var templateBundle = &templates.Bundle{
	Loader:    templates.FileSystemLoader("templates"),
	DebugMode: func(c context.Context) bool {return true}, //info.IsDevAppServer,
	FuncMap: template.FuncMap{
		"fmtDate": func(date time.Time) string {
			return date.Format("1-2-2006")
		},
	},
}

type app struct {
	numericProjectID string
	appID string
	isOnGCE bool

	cloudTasksClient *cloudtasks.Client
}

func pageBase(s app) router.MiddlewareChain {
	a := auth.Authenticator{
		Methods: []auth.Method{},
	}

	if s.isOnGCE && false {
		// TODO: get the backend service name etc and use the other AudFor method.
		a.Methods = append(a.Methods, &iap.IAPAuthMethod{Aud: iap.AudForGAE(s.numericProjectID, s.appID)})
	} else if false {
		// This just authenticates the user. If we want to request delegated permission to access the
		// user's resources from other apps, we'll need to initiate an OAuth2 flow as though IAP doesn't
		// exist.
		a.Methods = append(a.Methods, &iap.IAPAuthMethod{Aud: iap.AudForGAE(s.numericProjectID, s.appID)})
	}

	return router.NewMiddlewareChain().Extend(
		//.Extend(a.GetMiddleware())
			templates.WithTemplates(templateBundle),
	)
}

func main() {
	flag.Parse()
	logging.Infof(context.Background(), "instance running on GCE: %v", metadata.OnGCE())

	numericProjectID, err := metadata.NumericProjectID()
	if err != nil {
		logging.Errorf(context.Background(), "getting numeric project ID: %v", err)
	}
	appID, err := metadata.ProjectID()
	if err != nil {
		logging.Errorf(context.Background(), "getting project ID: %v", err)
	}

	modules := []module.Module{
		gaeemulation.NewModuleFromFlags(),
		cfgmodule.NewModuleFromFlags(),
		cloudtasksmodule.NewModuleFromFlags(),
	}
	cloudtasksCfg := cloudtasksmodule.ConfigFromFlags()
	server.Main(nil, modules, func(srv *server.Server) error {
		fmt.Printf("\n\nsrv.Options: %+v\n\n", srv.Options)
		if appID == "" {
			appID = srv.Options.CloudProject
		}

		ctClient, err := cloudtasksCfg.NewClient(srv.Context)
		// *When* should we call ctClient.Close()? Doing it here prematurely closes the client
		// and subsequent RPCs all fail.  Should we even care about this?
		// defer ctClient.Close()
		if err != nil {
			return err
		}

		s := app{
			numericProjectID,
			appID,
			metadata.OnGCE(),
			ctClient,
		}

		basemw := pageBase(s)
		srv.Routes.GET("/", basemw, mainHandler)
		srv.Routes.GET("/cloudtasks", basemw, s.cloudTasksHandler)

		return nil
	})
}

func mainHandler(ctx *router.Context) {
	c, w, _ := ctx.Context, ctx.Writer, ctx.Request
	var isGoogler bool
	var isAnonymous bool
	var user string
	var err error
	if userIdentity := auth.CurrentIdentity(c); userIdentity == identity.AnonymousIdentity {
		isAnonymous = true
		isGoogler = false
	} else {
		user = userIdentity.Email()
		isAnonymous = false
		isGoogler, err = auth.IsMember(c, authGroup)
		if err != nil {
			http.Error(w, "failed to determine chopsdash membership status", http.StatusInternalServerError)
			logging.Errorf(c, "failed to determine chopsdash membership status: %v", err)
			return
		}
	}

	templates.MustRender(c, w, "pages/home.html", templates.Args{
		"IsAnoymous": isAnonymous,
		"User":       user,
		"IsGoogler":  isGoogler,
		"IsTrooper":  false,
	})
}

func (s *app) cloudTasksHandler(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer
	req := &taskspb.CreateTaskRequest{
		Parent: "projects/seanmccullough-test/locations/us-central1/queues/default",
		Task: &taskspb.Task{
			MessageType: &taskspb.Task_AppEngineHttpRequest{
				AppEngineHttpRequest: &taskspb.AppEngineHttpRequest{
					HttpMethod:  taskspb.HttpMethod_GET,
					RelativeUri: fmt.Sprintf("/_task/no_implemented_yet"),
				},
			},
		},

	}
	logging.Errorf(c, "req: %+v", req)
	_, err := s.cloudTasksClient.CreateTask(c, req)
	if err != nil {
		http.Error(w, "error creating task", http.StatusInternalServerError)
		logging.Errorf(c, "creating task: %+v", err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

