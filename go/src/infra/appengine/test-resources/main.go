// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"net/http"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/config/server/cfgmodule"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/router"

	"infra/appengine/test-resources/api"
	"infra/appengine/test-resources/internal/testmetrics"
)

var (
	stats *testResourcesServer
)

type IClient interface {
	UpdateSummary(context.Context, *api.UpdateMetricsTableRequest) (*api.UpdateMetricsTableResponse, error)
	UpdateDateSummary(context.Context, civil.Date) error
}

func main() {

	modules := []module.Module{
		cfgmodule.NewModuleFromFlags(),
		gaeemulation.NewModuleFromFlags(),
	}
	server.Main(nil, modules, func(srv *server.Server) error {
		client, err := setupClient(srv.Context)
		if err != nil {
			return err
		}
		stats = &testResourcesServer{
			Client: client,
		}
		srv.Options.DefaultRequestTimeout = time.Minute * 10
		srv.Routes.GET("/test_resources.Stats/update", nil, updateDailySummary)
		api.RegisterStatsServer(srv, stats)
		return nil
	})
}

func updateDailySummary(c *router.Context) {
	previousDateTime := time.Now().AddDate(0, 0, -1)
	date := previousDateTime.Format("2006-01-02")

	cDate, err := civil.ParseDate(date)
	if err != nil {
		errors.Log(c.Context, err)
		return
	}

	err = stats.Client.UpdateDateSummary(c.Context, cDate)
	if err != nil {
		errors.Log(c.Context, err)
		return
	}

	c.Writer.WriteHeader(http.StatusOK)
}

func setupClient(ctx context.Context) (*testmetrics.Client, error) {
	bqClient, err := bigquery.NewClient(ctx, "chromium-test-resources")
	if err != nil {
		return nil, err
	}
	var client = &testmetrics.Client{
		BqClient: bqClient,
	}
	err = client.Init()
	if err != nil {
		return nil, err
	}
	return client, nil
}

type testResourcesServer struct {
	Client IClient
}

func (s *testResourcesServer) UpdateMetricsTable(ctx context.Context, req *api.UpdateMetricsTableRequest) (*api.UpdateMetricsTableResponse, error) {
	resp, err := s.Client.UpdateSummary(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
