// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"fmt"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/api/v1"
	"infra/tricium/appengine/common"
)

// ConfigServer represents the Tricium pRPC Config server.
type configServer struct{}

var server = &configServer{}

// Validate validates a project config.
func (*configServer) Validate(c context.Context, req *admin.ValidateRequest) (*admin.ValidateResponse, error) {
	if req.ProjectConfig == nil {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing project config")
	}
	pc, err := validate(c, req, &common.LuciConfigProvider{})
	if err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to validate config")
	}
	return &admin.ValidateResponse{ValidatedConfig: pc}, nil
}

func validate(c context.Context, req *admin.ValidateRequest, cp common.ConfigProvider) (*tricium.ProjectConfig, error) {
	// TODO(emso): OK to alter the incoming request configs?
	sc := req.ServiceConfig
	if sc == nil {
		var err error
		sc, err = cp.GetServiceConfig(c)
		if err != nil {
			return nil, fmt.Errorf("failed to get service config: %v", err)
		}
	}
	flatten(sc.Analyzers)
	flatten(req.ProjectConfig.Analyzers)
	if err := merge(sc, req.ProjectConfig); err != nil {
		return nil, fmt.Errorf("failed to merge configs: %v", err)
	}
	filter(req.ProjectConfig)
	if err := checks(req.ProjectConfig); err != nil {
		return nil, fmt.Errorf("failed to check merged config: %v", err)
	}
	return req.ProjectConfig, nil
}

// flatten transforms the given project config to flatten impl fields with multiple platforms to several impl fields with one platform each.
func flatten(analyzers []*tricium.Analyzer) {
	for _, a := range analyzers {
		impls := []*tricium.Impl{}
		for _, i := range a.Impls {
			if len(i.Platforms) <= 1 {
				// Only one platform, let's stop here and continue.
				continue
			}
			for k, p := range i.Platforms {
				if k == 0 {
					// First platform OK, continue.
					continue
				}
				// Second or more platform, flatten..
				impls = append(impls, &tricium.Impl{
					Platforms:    []*tricium.Platform{p}, // only this platform
					CipdPackages: i.CipdPackages,
					Recipe:       i.Recipe,
					Cmd:          i.Cmd,
					Deadline:     i.Deadline,
				})
			}
			// Let this impl get the first platform (the one we skipped above).
			i.Platforms = []*tricium.Platform{i.Platforms[0]}
		}
		// Add the new impls we found.
		a.Impls = append(a.Impls, impls...)
	}
}

// merge merges the project config with the service config, applying override rules.
func merge(sc *tricium.ServiceConfig, pc *tricium.ProjectConfig) error {
	// TODO(emso): merge configs, selected analyzer and needed info (after overrides are applied) are included,
	// Possible errors:
	//   “no matching analyzer ANALYZER for selection”
	//   “no matching implementation PLATFORM for selected analyzer ANALYZER”
	//   “missing Analyzer.name field”
	//   “missing Analyzer.impl.platform field for ANALYZER”
	// Override rules:
	// Replace service analyzer specification with any project specification of Analyzer.path_filter (fully replace, regardless of length and content),
	// Analyzer.impl for matching Analyze.impl.platform values (append non-matching),
	// Analyzer.config_def for matching Analyzer.config_def.name values (append non-matching config).
	// Ignore and warn of any attempt to override analyzer data-dependencies, Analyzer.provides and Analyzer.needs.
	// Possible errors:
	//   “override of data-dependencies of ANALYZER not allowed”
	return nil
}

func filter(pc *tricium.ProjectConfig) {
	// TODO(emso): filter out disabled analyzers
}

func checks(pc *tricium.ProjectConfig) error {
	return nil
}
