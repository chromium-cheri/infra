// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"fmt"

	"golang.org/x/net/context"

	"github.com/golang/protobuf/proto"
	ds "github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/luci_config/server/cfgclient"
	"github.com/luci/luci-go/luci_config/server/cfgclient/textproto"

	"infra/tricium/api/admin/v1"
	"infra/tricium/api/v1"
)

// Provider supplies Tricium service and project configs.
type Provider interface {
	GetServiceConfig(c context.Context) (*tricium.ServiceConfig, error)
	GetProjectConfig(c context.Context, project string) (*tricium.ProjectConfig, error)
}

// GetConfigs loads the service and project config for the provided project using the provided provider.
func GetConfigs(c context.Context, p Provider, project string) (*tricium.ServiceConfig, *tricium.ProjectConfig, error) {
	sc, err := p.GetServiceConfig(c)
	if err != nil {
		return nil, nil, err
	}
	pc, err := p.GetProjectConfig(c, project)
	if err != nil {
		return sc, nil, err
	}
	return sc, pc, err
}

// LuciConfigProvider supplies Tricium configs stored in luci-config.
type LuciConfigProvider struct {
}

// GetServiceConfig loads the service config from luci-config.
func (*LuciConfigProvider) GetServiceConfig(c context.Context) (*tricium.ServiceConfig, error) {
	ret := &tricium.ServiceConfig{}
	if err := cfgclient.Get(c, cfgclient.AsService, "services/tricium-dev", "service.cfg", textproto.Message(ret), nil); err != nil {
		return nil, fmt.Errorf("failed to get service config: %v", err)
	}
	return ret, nil
	/*
		// TODO(emso): Read service config from luci-config.
		return &tricium.ServiceConfig{
			SwarmingWorkerTopic: "projects/tricium-dev/topics/worker-completion",
			Platforms: []*tricium.Platform_Details{
				{
					Name: tricium.Platform_UBUNTU,
					Dimensions: []string{
						"pool:default",
						"os:Ubuntu-14.04",
						"cpu:x86",
					},
					HasRuntime: true,
				},
			},
			DataDetails: []*tricium.Data_TypeDetails{
				{
					Type:               tricium.Data_GIT_FILE_DETAILS,
					IsPlatformSpecific: false,
				},
				{
					Type:               tricium.Data_RESULTS,
					IsPlatformSpecific: true,
				},
			},
			Analyzers: []*tricium.Analyzer{
				{
					Name:      "Hello",
					Needs:     tricium.Data_GIT_FILE_DETAILS,
					Provides:  tricium.Data_RESULTS,
					Owner:     "emso@chromium.org",
					Component: "monorail:Infra>CodeAnalysis",
					Impls: []*tricium.Impl{
						{
							RuntimePlatform:     tricium.Platform_UBUNTU,
							ProvidesForPlatform: tricium.Platform_UBUNTU,
							Impl: &tricium.Impl_Cmd{
								Cmd: &tricium.Cmd{
									Exec: "python",
									Args: []string{
										"-c",
										"import os; import json; import sys; " +
											"p = sys.argv[1] + \"/tricium/data/\"; " +
											"b = 0 if os.path.exists(p) else os.makedirs(p); f = open(p + \"results.json\", \"w\"); " +
											"c={}; c[\"category\"]=\"Hello\"; c[\"message\"]=\"Hello\"; d={}; d[\"platforms\"]=0; d[\"comment\"]=c; " +
											"json.dump(d, f); f.close()",
										"${ISOLATED_OUTDIR}",
									},
								},
							},
							Deadline: 30,
						},
					},
				},
			},
			Projects: []*tricium.ProjectDetails{
				{
					Name: "playground/gerrit-tricium",
					RepoDetails: &tricium.RepoDetails{
						Kind: tricium.RepoDetails_GIT,
						GitDetails: &tricium.GitRepoDetails{
							Repository: "https://chromium.googlesource.com/playground/gerrit-tricium",
							Ref:        "master",
						},
					},
					SwarmingServiceAccount: "swarming@tricium-dev.iam.gserviceaccount.com",
				},
			},
		}, nil
	*/
}

// GetProjectConfig loads the project config for the provided project from luci-config.
func (*LuciConfigProvider) GetProjectConfig(c context.Context, p string) (*tricium.ProjectConfig, error) {
	// TODO(emso): Read project config from luci-config.
	return &tricium.ProjectConfig{
		Name: "playground/gerrit-tricium",
		Acls: []*tricium.Acl{
			{
				Role:  tricium.Acl_REQUESTER,
				Group: "tricium-playground-requesters",
			},
		},
		Selections: []*tricium.Selection{
			{
				Analyzer: "Hello",
				Platform: tricium.Platform_UBUNTU,
			},
		},
	}, nil
}

// MockProvider mocks the Provider interface.
type MockProvider struct {
}

// GetServiceConfig is part of a mock Provider interface.
//
// Tests using the return value should implement their own mock.
func (*MockProvider) GetServiceConfig(c context.Context) (*tricium.ServiceConfig, error) {
	return &tricium.ServiceConfig{}, nil
}

// GetProjectConfig is part of a mock Provider interface.
//
// Tests using the return value should implement their own mock.
func (*MockProvider) GetProjectConfig(c context.Context, p string) (*tricium.ProjectConfig, error) {
	return &tricium.ProjectConfig{}, nil
}

// Workflow config entry for storing in datastore.
type Workflow struct {
	ID int64 `gae:"$id"`

	// Serialized workflow config proto.
	SerializedWorkflow []byte `gae:",noindex"`
}

// WorkflowProvider provides a workflow config from a project or a run ID.
type WorkflowProvider interface {
	ReadConfigForRun(context.Context, int64) (*admin.Workflow, error)
}

// DatastoreWorkflowConfigProvider provides workflow configurations from Datastore.
type DatastoreWorkflowConfigProvider struct {
}

// ReadConfigForRun provides workflow configurations for a run ID from Datastore.
func (*DatastoreWorkflowConfigProvider) ReadConfigForRun(c context.Context, runID int64) (*admin.Workflow, error) {
	wfb := &Workflow{ID: runID}
	if err := ds.Get(c, wfb); err != nil {
		return nil, err
	}
	wf := &admin.Workflow{}
	if err := proto.Unmarshal(wfb.SerializedWorkflow, wf); err != nil {
		return nil, err
	}
	return wf, nil
}
