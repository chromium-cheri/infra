// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"fmt"
	"github.com/luci/luci-go/common/logging"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/api/v1"
	"infra/tricium/appengine/common"
)

func (*configServer) GenerateWorkflow(c context.Context, req *admin.GenerateWorkflowRequest) (*admin.GenerateWorkflowResponse, error) {
	if req.Project == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing project name")
	}
	wf, err := generate(c, req, &common.LuciConfigProvider{})
	if err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to validate config")
	}
	return &admin.GenerateWorkflowResponse{Workflow: wf}, nil
}

func generate(c context.Context, req *admin.GenerateWorkflowRequest, cp common.ConfigProvider) (*admin.Workflow, error) {
	pc, err := cp.GetProjectConfig(c, req.Project)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to get project config: %v", err)
		return nil, err
	}
	vpc, err := validate(c, &admin.ValidateRequest{ProjectConfig: pc}, cp)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to validate project config: %v", err)
		return nil, err
	}
	var workers []*admin.Worker
	var analyzers map[string]*tricium.Analyzer
	for _, s := range vpc.Selections {
		_, ok := analyzers[s.Analyzer]
		if !ok {
			a, err := tricium.LookupProjectAnalyzer(vpc, s.Analyzer)
			if err != nil {
				logging.WithError(err).Errorf(c, "failed to lookup project analyzer: %v", err)
				return nil, err
			}
			analyzers[s.Analyzer] = a
		}
		if includeAnalyzer(analyzers[s.Analyzer], req.GetPaths()) {
			workers = append(workers, createWorker(s, analyzers[s.Analyzer]))
		}
	}
	err = resolveSuccessorWorkers(workers, tricium.Data_GIT_FILE_DETAILS)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to lookup project analyzer: %v", err)
		return nil, err
	}
	return &admin.Workflow{Workers: workers}, nil
}

func includeAnalyzer(a *tricium.Analyzer, paths []string) bool {
	if paths == nil || len(paths) == 0 {
		return true
	}
	/*
		for _, p := range paths {
			// TODO(emso): check against blob, needs a match to be included
		}
	*/
	return false
}

func createWorker(s *tricium.Selection, a *tricium.Analyzer) *admin.Worker {
	// TODO(emso): Create worker for each analyzer and platform:
	// - mangle name, analyzer_platform
	// - add provides, needs, replace $PLATFORM when needed
	// - find successor workers, taking $PLATFORM into account
	// - include dimensions
	// - include CIPD packages, for recipe-based impl, additionally add recipe CIPD packages
	// - for cmd-impl: add cmd as is and append config values, format --configDef ConfigValue
	// - for recipe-impl: create kitchen command using provided recipe info
	return &admin.Worker{Name: fmt.Sprintf("%s_%s", s.Analyzer, s.Platform)}
}

func resolveSuccessorWorkers(workers []*admin.Worker, rootData tricium.Data_Type) error {
	// TODO(emso): starting from the given root data resolve successor workers
	return nil
}
