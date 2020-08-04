// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"time"

	"cloud.google.com/go/compute/metadata"

	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/appengine/gaeauth/server"
	"go.chromium.org/luci/appengine/gaemiddleware/standard"
	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/discovery"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/templates"
	"golang.org/x/net/context"
	"google.golang.org/api/idtoken"
	"google.golang.org/appengine"

	dashpb "infra/appengine/dashboard/api/dashboard"
)

const authGroup = "chopsdash-access"

var templateBundle = &templates.Bundle{
	Loader:    templates.FileSystemLoader("templates"),
	DebugMode: info.IsDevAppServer,
	FuncMap: template.FuncMap{
		"fmtDate": func(date time.Time) string {
			return date.Format("1-2-2006")
		},
	},
}

func newRPCServer() *prpc.Server {
	return &prpc.Server{
		AccessControl: func(c context.Context, origin string) bool {
			return true
		},
		Authenticator: &auth.Authenticator{
			Methods: []auth.Method{server.CookieAuth},
		},
	}
}

func pageBase(numericProjectID, appID string) router.MiddlewareChain {
	a := auth.Authenticator{
		Methods: []auth.Method{
			&IAPAuthMethod{numericProjectID, appID},
			&server.OAuth2Method{Scopes: []string{server.EmailScope}},
			&server.InboundAppIDAuthMethod{},
			server.CookieAuth,
		},
	}
	return standard.Base().Extend(a.GetMiddleware()).Extend(
		templates.WithTemplates(templateBundle),
	)
}

func getIAPJWTHeader(c context.Context, r *http.Request) (string, error) {
	if jwtAssertion, ok := r.Header["X-Goog-Iap-Jwt-Assertion"]; ok {
		return jwtAssertion[0], nil
	}
	logging.Debugf(c, "No IAP JWT assertion present in request.")
	return "", fmt.Errorf("No X-Goog-Iap-Jwt-Assertion header present")
}

// validateJWTFromAppEngine validates a JWT found in the
// "x-goog-iap-jwt-assertion" header.
func validateJWTFromAppEngine(ctx context.Context, iapJWT, projectNumber, projectID string) (*idtoken.Payload, error) {
        // iapJWT := "YmFzZQ==.ZW5jb2RlZA==.and0" // req.Header.Get("X-Goog-IAP-JWT-Assertion")
        // projectNumber := "123456789"
        // projectID := "your-project-id"
        // projectID = appengine.AppID(ctx)
	project := os.Getenv("GOOGLE_CLOUD_PROJECT")
	appID := os.Getenv("GAE_DEPLOYMENT_ID")
	aud := fmt.Sprintf("/projects/%s/apps/%s", project, appID)
	logging.Infof(ctx, "aud: %q", aud)
        payload, err := idtoken.Validate(ctx, iapJWT, aud)
        if err != nil {
                return nil, fmt.Errorf("idtoken.Validate: %v", err)
        }

        // payload contains the JWT claims for further inspection or validation
        logging.Debugf(ctx, "payload: %v", payload)

        return payload, nil
}

type IAPAuthMethod struct {
	NumericProjectID string
	AppID string
}

func (a *IAPAuthMethod) Authenticate(ctx context.Context, r *http.Request) (*auth.User, error) {
	iapJwt, err := getIAPJWTHeader(ctx, r)
	if err != nil {
		logging.Errorf(ctx, "getting iap jwt header: %v", err)
		return nil, err
	}

	jwtPayload, err := validateJWTFromAppEngine(ctx, iapJwt, a.NumericProjectID, a.AppID)
	if err != nil {
		logging.Errorf(ctx, "validating iap jwt header: %v", err)
		return nil, err
	}

	email, ok := jwtPayload.Claims["email"]
	if !ok {
		return nil, fmt.Errorf("No email claim")
	}

	emailStr := email.(string)
	ret := &auth.User{
		Identity: identity.Identity("user:"+emailStr),
		Email: emailStr,
	}
	logging.Debugf(ctx, "auth.User: %+v", ret)
	return ret,  nil
}

func main() {

	logging.Infof(context.Background(), "instance running on GCE: %v", metadata.OnGCE())

	numericProjectID, err := metadata.NumericProjectID()
	if err != nil {
		logging.Errorf(context.Background(), "getting numeric project ID: %v", err)
		numericProjectID = "333939141817"
	}
	projectID, err := metadata.ProjectID()
	if err != nil {
		logging.Errorf(context.Background(), "getting project ID: %v", err)
		projectID = "seanmccullough-test"
	}

	r := router.New()
	standard.InstallHandlers(r)
	base := pageBase(numericProjectID, projectID)
	r.GET("/", base, dashboard)
	http.DefaultServeMux.Handle("/", r)

	r.GET("/old", base, oldDashboard)
	http.DefaultServeMux.Handle("/old", r)

	api := newRPCServer()
	dashpb.RegisterChopsServiceStatusServer(api, &dashboardService{})
	dashpb.RegisterChopsAnnouncementsServer(api, &dashpb.DecoratedChopsAnnouncements{
		Service: &announcementsServiceImpl{},
		Prelude: announcementsPrelude,
	})
	discovery.Enable(api)
	api.InstallHandlers(r, standard.Base())
	appengine.Main()
}

func dashboard(ctx *router.Context) {
	c, w, r := ctx.Context, ctx.Writer, ctx.Request

	iapHeader, err := getIAPJWTHeader(c, r)
	if err != nil {
		logging.Errorf(c, "getting iap jwt header: %v", err)
	}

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
		"iapHeader":  iapHeader,
	})
}

func oldDashboard(ctx *router.Context) {
	c, w, r := ctx.Context, ctx.Writer, ctx.Request
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form",
			http.StatusInternalServerError)
		return
	}
	upto := r.Form.Get("upto")
	lastDate := time.Now()
	if upto != "" {
		unixInt, err := strconv.ParseInt(upto, 10, 64)
		if err != nil {
			logging.Infof(c, "%v, %v", err, lastDate)
			http.Error(w, "failed to parse \"upto\" date paramater",
				http.StatusBadRequest)
			return
		}
		dateFromParams := time.Unix(unixInt, 0)
		lastDate = dateFromParams
	}

	dates := []time.Time{}
	for i := 6; i >= 0; i-- {
		dates = append(dates, lastDate.AddDate(0, 0, -i))
	}

	// Lower limit of date span is pushed back for timezones that are behind
	// UTC and may have a current time that is still one calendar day behind the UTC
	// day. Incidents from the query that are too far back are filtered out
	// in the front end when all Dates are local.
	firstDateCushion := dates[0].AddDate(0, 0, -1)
	sla, nonSLA, err := createServicesPageData(c, firstDateCushion, lastDate)
	if err != nil {
		http.Error(w, "failed to create Services page data, see logs",
			http.StatusInternalServerError)
		return
	}

	templates.MustRender(c, w, "pages/dash.tmpl", templates.Args{
		"ChopsServices":  sla,
		"NonSLAServices": nonSLA,
		"Dates":          dates,
		"LastDate":       dates[6],
	})
}
