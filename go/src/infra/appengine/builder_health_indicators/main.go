// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"

	"go.chromium.org/luci/config/server/cfgmodule"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"

	"infra/appengine/builder_health_indicators/api"
)

func main() {
	modules := []module.Module{
		cfgmodule.NewModuleFromFlags(),
		gaeemulation.NewModuleFromFlags(),
	}
	server.Main(nil, modules, func(srv *server.Server) error {
		healthServer := &builderHealthServer{}
		api.RegisterBuilderHealthIndicatorsServer(srv, healthServer)
		return nil
	})
}

type builderHealthServer struct {
}

func (s *builderHealthServer) GenerateHealth(ctx context.Context, req *api.GenerateHealthRequest) (*api.GenerateHealthResponse, error) {
	fmt.Println("hello world")
	return &api.GenerateHealthResponse{}, nil
}
