// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	//"fmt"
	"html/template"
	"net/http"
	//"strconv"
	"time"

	"cloud.google.com/go/compute/metadata"

	//"go.chromium.org/gae/service/info"
	//"go.chromium.org/luci/appengine/gaeauth/server"
	"go.chromium.org/luci/appengine/gaemiddleware/standard"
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
	"google.golang.org/appengine"
)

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

type server struct {
	numericProjectID string
	appID string
	isOnGCE bool
}

func pageBase(s server) router.MiddlewareChain {
	a := auth.Authenticator{
		Methods: []auth.Method{},
	}
	if s.isOnGCE {
		// TODO: get the backend service name etc and use the other AudFor method.
		a.Methods = append(a.Methods, &iap.IAPAuthMethod{Aud: iap.AudForGAE(s.numericProjectID, s.appID)})
	} else {
		// This just authenticates the user. If we want to request delegated permission to access the
		// user's resources from other apps, we'll need to initiate an OAuth2 flow as though IAP doesn't
		// exist.
		a.Methods = append(a.Methods, &iap.IAPAuthMethod{Aud: iap.AudForGAE(s.numericProjectID, s.appID)})
	}

	return standard.Base().Extend(a.GetMiddleware()).Extend(
		templates.WithTemplates(templateBundle),
	)
}

func main() {
	logging.Infof(context.Background(), "instance running on GCE: %v", metadata.OnGCE())

	numericProjectID, err := metadata.NumericProjectID()
	if err != nil {
		logging.Errorf(context.Background(), "getting numeric project ID: %v", err)
	}
	appID, err := metadata.ProjectID()
	if err != nil {
		logging.Errorf(context.Background(), "getting project ID: %v", err)
	}

	s := server{
		numericProjectID,
		appID,
		metadata.OnGCE(),
	}

	r := router.New()
	standard.InstallHandlers(r)
	base := pageBase(s)
	r.GET("/", base, mainHandler)
	http.DefaultServeMux.Handle("/", r)

	appengine.Main()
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
