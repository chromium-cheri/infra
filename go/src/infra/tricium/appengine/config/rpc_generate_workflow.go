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
	sc, err := cp.GetServiceConfig(c)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to get service config: %v", err)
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
		ok, err = includeAnalyzer(analyzers[s.Analyzer], req.GetPaths())
		if err != nil {
			logging.WithError(err).Errorf(c, "failed include analyzer check: %v", err)
			return nil, err
		}
		if ok {
			workers = append(workers, createWorker(s, sc, analyzers[s.Analyzer]))
		}
	}
	err = resolveSuccessorWorkers(workers, tricium.Data_GIT_FILE_DETAILS)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to lookup project analyzer: %v", err)
		return nil, err
	}
	return &admin.Workflow{Workers: workers}, nil
}

func includeAnalyzer(a *tricium.Analyzer, paths []string) (bool, error) {
	if paths == nil || len(paths) == 0 || a.PathFilters == nil || len(a.PathFilters) == 0 {
		return true, nil
	}
	for _, p := range paths {
		for _, f := range a.PathFilters {
			ok, err := Match(f, p)
			if err != nil {
				return false, fmt.Errorf("failed to check path filter %s for path %s", f, p)
			}
			if ok {
				return true, nil
			}
		}
	}
	return false, nil
}

// createWorker creates a worker from the provided analyzer, selection and service config.
//
// The provided analyzer is assumed to be flattened and verified.
func createWorker(s *tricium.Selection, sc *tricium.ServiceConfig, a *tricium.Analyzer) *admin.Worker {
	i := tricium.LookupImplForPlatform(a, s.Platfrom) // if flattened, there should be one platform.
	p := tricium.LookupPlatform(sc, s.Platform)       // if verified, the platform should be known.
	w := &admin.Worker{
		Name:         fmt.Sprintf("%s_%s", s.Analyzer, s.Platform),
		Needs:        a.Needs,
		Provides:     a.Provides,
		Platform:     p.Name,
		Dimensions:   p.Dimensions,
		CipdPackages: impl.CipdPackages,
		Deadline:     impl.Deadline,
	}
	if impl.GetRecipe() != nil {
		// TODO(emso): append recipe CIPD packages for kitchen
		// TODO(emso): add kitchen command
	} else {
		w.Cmd = i.Cmd
		for _, c := range s.Configs {
			w.Cmd.Args = append(w.Cmd.Args,
				[]string{
					fmt.Sprintf("--%v", c.Name),
					c.Value,
				}...)
		}
	}
	return w
}

func resolveSuccessorWorkers(workers []*admin.Worker, rootData tricium.Data_Type) error {
	// Create raw successor lists.
	var next map[string][]*admin.Worker
	for _, w := range workers {
		var n []*admin.Worker
		for _, ws := range workers {
			if w == ws {
				continue
			}
			if w.Provides == ws.Needs {
				n = append(n, ws)
			}
		}
		next[w.Name] = n
	}
	// Refine for platform; if multiple instances of the same analyzer, each with it's own platform,
	// in next list, let each successor be the root of a tree with workers for only that platform.
	for _, w := range workers {
		// Look for multiple invocations of the same analyzer
		n, _ := next[w.Name]
		for _, ws := range n {
			analyzer := strings.Split(n.Name, "_")[0]
		}
		// For multiple invocations, let each invocation tree be only for one platform
	}
	return nil
}
