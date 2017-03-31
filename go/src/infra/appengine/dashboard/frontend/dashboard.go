// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	dashapi "infra/appengine/dashboard/api/dashboard"
	"net/http"
	"time"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/gae/service/info"
	"github.com/luci/luci-go/appengine/gaeauth/server"
	"github.com/luci/luci-go/appengine/gaemiddleware"
	"github.com/luci/luci-go/server/auth"
	"github.com/luci/luci-go/server/router"
	"github.com/luci/luci-go/server/templates"
)

const (
	// alertRed represents paging alerts.
	alertRed = 1
	// alertYellow represents email alerts.
	alertYellow = 2
)

// PageData contains information needed by the template.
type PageData struct {
	ChopsServices  []dashapi.ChopsService
	NonSLAServices []dashapi.ChopsService
	Dates          []string
}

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
	//	r.GET("/store", gaemiddleware.BaseProd(), store)

}

func dashboard(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer
	dates := []string{}
	for i := 0; i < 7; i++ {
		dates = append(dates, time.Now().AddDate(0, 0, -i).Format("01-02-2006"))
	}
	services, nonSLAServices := makeFakeData()

	templates.MustRender(c, w, "dash.tmpl", templates.Args{
		"ChopsServices":  services,
		"NonSLAServices": nonSLAServices,
		"Dates":          dates,
	})
}

func makeFakeData() ([]dashapi.ChopsService, []dashapi.ChopsService) {
	incidents := []*dashapi.Incident{
		{
			Id:        "1",
			Open:      false,
			StartTime: "03-26-2017",
			EndTime:   "03-26-2017",
			Severity:  alertRed,
		},
		{
			Id:        "2",
			Open:      false,
			StartTime: "03-25-2017",
			EndTime:   "03-25-2017",
			Severity:  alertYellow,
		},
		{
			Id:        "3",
			Open:      true,
			StartTime: "03-28-2017",
			EndTime:   "",
			Severity:  alertRed,
		},
	}

	services := []dashapi.ChopsService{
		{
			Name:      "Monorail",
			Sla:       "http://www.google.com",
			Incidents: incidents,
		},
		{
			Name:      "Sheriff-O-Matic",
			Sla:       "http://www.google.com",
			Incidents: incidents,
		},
	}

	nonSLAServices := []dashapi.ChopsService{
		{Name: "CommitQueue", Incidents: incidents, Sla: ""},
		{Name: "CodeSearch", Incidents: incidents, Sla: ""},
	}

	return services, nonSLAServices
}

func store(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer
	monorail := dashapi.ChopsService{
		Name: "Monorail",
		Sla:  "http://www.google.com",
	}
	moKey := datastore.NewKey(c, "ChopsService", "monorail", 0, nil)
	if err := datastore.Put(c, moKey, &monorail); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	som := dashapi.ChopsService{
		Name: "Sheriff-O-Matic",
		Sla:  "http://www.google.com",
	}
	somKey := datastore.NewKey(c, "ChopsService", "som", 0, nil)
	if err := datastore.Put(c, somKey, &som); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
