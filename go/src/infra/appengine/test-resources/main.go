// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"net/http"
	"time"

	"cloud.google.com/go/bigquery"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/config/server/cfgmodule"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/router"

	"infra/appengine/test-resources/api"
	"infra/appengine/test-resources/internal/datasources"
)

func main() {

	modules := []module.Module{
		cfgmodule.NewModuleFromFlags(),
		gaeemulation.NewModuleFromFlags(),
	}
	server.Main(nil, modules, func(srv *server.Server) error {
		dsClient, err := setupDataSourceClient(srv.Context)
		if err != nil {
			return err
		}
		stats := &testResourcesServer{
			DataSources: dsClient,
		}
		srv.Options.DefaultRequestTimeout = time.Minute * 10
		srv.Routes.GET("/test_resources.Stats/update", nil, func(c *router.Context) {
			previousDateTime := time.Now().AddDate(0, 0, -1)
			date := previousDateTime.Format("2006-01-02")
			err := stats.DataSources.UpdateSummary(c.Context, date)
			if err != nil {
				errors.Log(c.Context, err)
			}
			c.Writer.WriteHeader(http.StatusOK)
		})
		api.RegisterStatsServer(srv, stats)
		return nil
	})
}

func setupDataSourceClient(ctx context.Context) (*datasources.Client, error) {
	bqClient, err := bigquery.NewClient(ctx, "chromium-test-resources")
	if err != nil {
		return nil, err
	}
	return &datasources.Client{
		Client: bqClient,
	}, nil
}

type testResourcesServer struct {
	DataSources *datasources.Client
}

func (s *testResourcesServer) UpdateMetricsTable(ctx context.Context, req *api.UpdateMetricsTableRequest) (*api.UpdateMetricsTableResponse, error) {
	for _, date := range req.Dates {
		err := s.DataSources.UpdateSummary(ctx, date)
		if err != nil {
			return nil, err
		}
	}
	return &api.UpdateMetricsTableResponse{}, nil
}
