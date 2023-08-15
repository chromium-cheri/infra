// Copyright 2016 The Chromium Authors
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
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/xsrf"
	"go.chromium.org/luci/server/cron"
	"go.chromium.org/luci/server/encryptedcookies"
	_ "go.chromium.org/luci/server/encryptedcookies/session/datastore"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/secrets"
	_ "go.chromium.org/luci/server/tq/txn/datastore"
	"google.golang.org/grpc"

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

type SOMHandlers struct {
	// IsStaging is true if this is either a local dev server or on the staging GAE server
	IsStaging bool
	// IsDevAppServer is true if this is running locally instead of on GAE
	IsDevAppServer bool
	// CloudProject is the cloud project this is running as
	CloudProject string
}

func (s *SOMHandlers) indexPage(ctx *router.Context) {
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
	if !s.IsStaging {
		logging.Debugf(c, "Using production GA ID for app %s", s.CloudProject)
		AnalyticsID = productionAnalyticsID
	}

	trees, err := handler.GetTrees(c)
	if err != nil {
		logging.Errorf(c, "while getting trees: %s", err)
	}

	data := map[string]interface{}{
		"User":           user.Email(),
		"LogoutUrl":      logoutURL,
		"IsDevAppServer": s.IsDevAppServer,
		"IsStaging":      s.IsStaging,
		"XsrfToken":      tok,
		"AnalyticsID":    AnalyticsID,
		"Trees":          string(trees),
	}

	err = mainPage.Execute(w, data)
	if err != nil {
		logging.Errorf(c, "while rendering index: %s", err)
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

func newBugQueueHandler(c context.Context, options *SOMHandlers) *handler.BugQueueHandler {
	var issueClientV3 handler.IssueClient
	if options.IsDevAppServer {
		issueClientV3 = FakeMonorailIssueClient{}
	} else {
		monorailV3Client, _ := client.NewMonorailV3Client(c)
		issueClientV3 = monorailv3.NewIssuesPRPCClient(monorailV3Client)
	}
	// TODO (nqmtuan): Handle error here
	bqh := &handler.BugQueueHandler{
		MonorailIssueClient:    issueClientV3,
		DefaultMonorailProject: "",
	}
	return bqh
}

func (s *SOMHandlers) refreshBugQueueHandler(ctx context.Context) error {
	bqh := newBugQueueHandler(ctx, s)
	return bqh.RefreshBugQueueHandler(ctx)
}

func (s *SOMHandlers) getBugQueueHandler(ctx *router.Context) {
	bqh := newBugQueueHandler(ctx.Request.Context(), s)
	bqh.GetBugQueueHandler(ctx)
}

func (s *SOMHandlers) getUncachedBugsHandler(ctx *router.Context) {
	bqh := newBugQueueHandler(ctx.Request.Context(), s)
	bqh.GetUncachedBugsHandler(ctx)
}

// FakeMonorailIssueClient is a fake client that is used when running locally
// because the calls to Monorail always fail.  This prevents waiting for the
// 60 second timeout.
//
// Any functionality using monorail must be tested when deployed to AppEngine.
type FakeMonorailIssueClient struct{}

func (ic FakeMonorailIssueClient) SearchIssues(c context.Context, req *monorailv3.SearchIssuesRequest, ops ...grpc.CallOption) (*monorailv3.SearchIssuesResponse, error) {
	return &monorailv3.SearchIssuesResponse{}, nil
}

func (ic FakeMonorailIssueClient) MakeIssue(c context.Context, req *monorailv3.MakeIssueRequest, opts ...grpc.CallOption) (*monorailv3.Issue, error) {
	projectRes := req.Parent
	return &monorailv3.Issue{
		Name:    fmt.Sprintf("%s/issues/123", projectRes),
		Summary: req.Issue.Summary,
		Status:  req.Issue.Status,
	}, nil
}

// Creates an issue.
func (ic FakeMonorailIssueClient) InsertIssue(ctx context.Context, in *monorail.InsertIssueRequest, opts ...grpc.CallOption) (*monorail.InsertIssueResponse, error) {
	return &monorail.InsertIssueResponse{}, nil
}

// Posts a comment to an issue. Can update issue attributes, such as status.
func (ic FakeMonorailIssueClient) InsertComment(ctx context.Context, in *monorail.InsertCommentRequest, opts ...grpc.CallOption) (*monorail.InsertCommentResponse, error) {
	return &monorail.InsertCommentResponse{}, nil
}

// Lists issues from a project.
func (ic FakeMonorailIssueClient) IssuesList(ctx context.Context, in *monorail.IssuesListRequest, opts ...grpc.CallOption) (*monorail.IssuesListResponse, error) {
	return &monorail.IssuesListResponse{}, nil
}

// GetIssue gets an issue by id.
func (ic FakeMonorailIssueClient) GetIssue(ctx context.Context, in *monorail.GetIssueRequest, opts ...grpc.CallOption) (*monorail.Issue, error) {
	return &monorail.Issue{}, nil
}

// ListComments returns comments of an issue.
func (ic FakeMonorailIssueClient) ListComments(ctx context.Context, in *monorail.ListCommentsRequest, opts ...grpc.CallOption) (*monorail.ListCommentsResponse, error) {
	return &monorail.ListCommentsResponse{}, nil
}

func newAnnotationHandler(ctx context.Context, options *SOMHandlers) *handler.AnnotationHandler {
	bqh := newBugQueueHandler(ctx, options)
	var issueClient handler.AnnotationsIssueClient

	if options.IsDevAppServer {
		// Disable monorail calls for locally run servers.
		issueClient = &FakeMonorailIssueClient{}
	} else {
		// TODO (nqmtuan): Handle error here
		monorailV3Client, _ := client.NewMonorailV3Client(ctx)
		issueClient = monorailv3.NewIssuesPRPCClient(monorailV3Client)
	}
	return &handler.AnnotationHandler{
		Bqh:                 bqh,
		MonorailIssueClient: issueClient,
	}
}

func (s *SOMHandlers) refreshAnnotationsHandler(ctx context.Context) error {
	ah := newAnnotationHandler(ctx, s)
	return ah.RefreshAnnotationsHandler(ctx)
}

func (s *SOMHandlers) getAnnotationsHandler(ctx *router.Context) {
	ah := newAnnotationHandler(ctx.Request.Context(), s)
	activeKeys := map[string]interface{}{}
	activeAlerts := handler.GetAlerts(ctx, true, false)
	for _, alrt := range activeAlerts.Alerts {
		activeKeys[alrt.Key] = nil
	}
	ah.GetAnnotationsHandler(ctx, activeKeys)
}

func (s *SOMHandlers) postAnnotationsHandler(ctx *router.Context) {
	ah := newAnnotationHandler(ctx.Request.Context(), s)
	ah.PostAnnotationsHandler(ctx)
}

func (s *SOMHandlers) fileBugHandler(ctx *router.Context) {
	ah := newAnnotationHandler(ctx.Request.Context(), s)
	ah.FileBugHandler(ctx)
}

func main() {
	// Additional modules that extend the server functionality.
	modules := []module.Module{
		cron.NewModuleFromFlags(),
		encryptedcookies.NewModuleFromFlags(),
		gaeemulation.NewModuleFromFlags(),
		secrets.NewModuleFromFlags(),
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

		somHandlers := &SOMHandlers{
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
		srv.Routes.GET("/api/v1/annotations/:tree", protected, somHandlers.getAnnotationsHandler)
		srv.Routes.POST("/api/v1/annotations/:tree/:action", protected, somHandlers.postAnnotationsHandler)
		srv.Routes.POST("/api/v1/filebug/", protected, somHandlers.fileBugHandler)
		srv.Routes.GET("/api/v1/bugqueue/:label", protected, somHandlers.getBugQueueHandler)
		srv.Routes.GET("/api/v1/bugqueue/:label/uncached/", protected, somHandlers.getUncachedBugsHandler)
		srv.Routes.GET("/api/v1/revrange/:host/:repo", basemw, handler.GetRevRangeHandler)
		srv.Routes.GET("/api/v1/testexpectations", protected, handler.GetLayoutTestsHandler)
		srv.Routes.POST("/api/v1/testexpectation", protected, handler.PostLayoutTestExpectationChangeHandler)
		srv.Routes.GET("/logos/:tree", protected, handler.GetTreeLogoHandler)
		srv.Routes.GET("/_/autocomplete/:query", protected, handler.GetUserAutocompleteHandler)
		srv.Routes.POST("/_/clientmon", basemw, handler.PostClientMonHandler)
		// Non-public endpoints.
		cron.RegisterHandler("bugqueue", somHandlers.refreshBugQueueHandler)
		cron.RegisterHandler("annotations_flush_old", handler.FlushOldAnnotationsHandler)
		cron.RegisterHandler("annotations_refresh", somHandlers.refreshAnnotationsHandler)
		cron.RegisterHandler("alerts_flush_old", handler.FlushOldAlertsHandler)
		// Ignore reqeuests from builder-alerts rather than 404.
		srv.Routes.GET("/alerts", nil, noopHandler)
		srv.Routes.POST("/alerts", nil, noopHandler)

		srv.Routes.NotFound(basemw, somHandlers.indexPage)

		return nil
	})
}
