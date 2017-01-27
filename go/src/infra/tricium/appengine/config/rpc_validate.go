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
	if err := flatten(sc.Analyzers); err != nil {
		return nil, fmt.Errorf("failed to flatten service config: %v", err)
	}
	if err != flatten(req.ProjectConfig.Analyzers); err != nil {
		return nil, fmt.Errorf("failed to flatten project config: %v", err)
	}
	if err := merge(sc, req.ProjectConfig); err != nil {
		return nil, fmt.Errorf("failed to merge configs: %v", err)
	}
	if err := checks(req.ProjectConfig); err != nil {
		return nil, fmt.Errorf("failed to check merged config: %v", err)
	}
	return req.ProjectConfig, nil
}

// flatten flattens the given project config.
//
// Impl fields with multiple platforms are transformed to several impl fields with one platform each.
//
// Errors:
//  - missing platform field for impl
func flatten(analyzers []*tricium.Analyzer) error {
	for _, a := range analyzers {
		impls := []*tricium.Impl{}
		for _, i := range a.Impls {
			if len(i.Platforms) == 0 {
				return fmt.Errorf("missing platform for impl for analyzer %s", a.Name)
			}
			if len(i.Platforms) <= 1 {
				// Only one platform, let's stop here and continue.
				continue
			}
			for k, p := range i.Platforms {
				if k == 0 {
					// First platform OK, continue.
					continue
				}
				// Second or more platform, flatten.
				impls = append(impls, &tricium.Impl{
					Platforms:    []string{p}, // only this platform
					CipdPackages: i.CipdPackages,
					Recipe:       i.Recipe,
					Cmd:          i.Cmd,
					Deadline:     i.Deadline,
				})
			}
			// Let this impl get the first platform (the one we skipped above).
			i.Platforms = []string{i.Platforms[0]}
		}
		// Add the new impls we found.
		a.Impls = append(a.Impls, impls...)
	}
	return nil
}

// merge merges the project config with the service config.
//
// The provided configs are assumed to flattened, that is, have one platform field per impl field.
// Override ruls are applie while merging.
func merge(sc *tricium.ServiceConfig, pc *tricium.ProjectConfig) (*tricium.ProjectConfig, error) {
	res := &tricium.ProjectConfig{
		Name:       pc.Name,
		Acls:       pc.Acls,
		Selections: pc.Selections,
	}
	analyzers := map[string]*tricium.Analyzer{}
	for _, s := range pc.Selections {
		// Get merged analyzer definition.
		if _, ok := analyzers[s.Analyzer]; !ok {
			a, err := lookupAndMergeAnalyzer(s.Name, sc, pc)
			if err != nil {
				return nil, err
			}
			analyzers[s.Analyzer] = a
			res.Analyzers = append(res.Analyzers, a)
		}
		if !analyzers[s.Analyzer].SupportsPlatform(s.Platform) {
			return nil, fmt.Errorf("no support for platform %s by analyzer %s", s.Platform, s.Analyzer)
		}
		for _, c := range s.Config {
			if !analyzers[s.Analyzer].SupportsConfig(s.Config) {
				return nil, fmt.Errorf("no support for config %s by analyzer %s", c.Name, s.Analyze)
			}
		}
	}
	return res, nil
}

// lookupAnalyzer looks up the requested analyzer in the given configs and returns a merged version.
//
// In merging, the following override rules are applied:
// - existence of project path_filters fully replace any service path_filters.
// - project impl for platform fully replace service impl for the same platform
// - project owner, component
// Errors:
//  - analyzer missing
//  - analyzer name field missing
//  - override of data dependency in service config
func lookupAndMergeAnalyzer(analyzer string, sc *tricium.ServiceConfig, pc *tricium.ProjectConfig) (*tricium.Analyzer, error) {
	res := *tricium.Analyzer{Name: analyzer}
	sca, err := sc.LookupAnalyzer(analyzer)
	if err != nil {
		return nil, fmt.Errorf("failed to lookup analyzer %s in service config", analyzer)
	}
	if sca != nil {
		if sca.GetNeeds() == tricium.Data_NONE || sca.GetProvides() == tricium.Data_NONE {
			return nil, fmt.Errorf("service analyzer config must have data dependencies, analyzer: %s", analyzer)
		}
		res.Needs = sca.Needs
		res.Provides = sca.Provides
		res.PathFilters = sca.PathFilters
		res.Owner = sca.Owner
		res.Component = sca.Component
		res.ConfigDefs = sca.ConfigDefs
		res.Impls = sca.Impls
	}
	pca, err := pc.LookupAnalyzer(analyzer)
	if err != nil {
		return nil, fmt.Errorf("failed to lookup analyzer %s in project config", analyzer)
	}
	if pca != nil {
		if sca != nil && (pca.GetNeeds() != tricium.Data_NONE || pca.GetProvider() != tricium.Data_NONE) {
			return nil, fmt.Errorf("override of analyzer data dependencies not allowed, analyzer: %s", analyzer)
		}
		if pca.GetPathFilters() != nil {
			res.PathFilters = pca.PathFilters
		}
		if pca.GetOwner() != "" {
			res.Owner = pca.Owner
		}
		if pca.GetComponent() != "" {
			res.Component = pca.Component
		}
		res.ConfigDefs = mergeConfigDefs(sca.ConfigDefs, pca.ConfigDefs)
		res.Impls = mergeImpls(sca.Impls, pca.Impls)
	}
	if sca == nil && pca == nil {
		return nil, errors.New("unknown analyzer %s", analyzer)
	}
	return res, nil
}

func mergeConfigDefs(scd []*tricium.ConfigDef, pcd []*tricium.ConfigDef) []*tricium.ConfigDef {
	// TODO(emso): merge config defs
	return []*tricium.ConfigDef{}
}

func mergeImpls(sci []*tricium.Impls, pci []*tricium.Impls) []*tricium.Impls {
	// TODO(emso): merge impls
	return []*tricium.Impl{}
}

func checks(pc *tricium.ProjectConfig) error {
	return nil
}
