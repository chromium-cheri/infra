// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"errors"

	"golang.org/x/net/context"

	"github.com/golang/protobuf/proto"
	ds "github.com/luci/gae/service/datastore"

	"infra/tricium/api/admin/v1"
	"infra/tricium/api/v1"
)

// ConfigProvider supplies Tricium service and project configs.
type ConfigProvider interface {
	GetServiceConfig(c context.Context) (*tricium.ServiceConfig, error)
	GetProjectConfig(c context.Context, project string) (*tricium.ProjectConfig, error)
}

// LuciConfigProvider supplies Tricium configs stored in luci-config.
type LuciConfigProvider struct {
}

// GetServiceConfig loads the service config from luci-config.
func (*LuciConfigProvider) GetServiceConfig(c context.Context) (*tricium.ServiceConfig, error) {
	// TODO(emso): Read service config from luci-config.
	// TODO(emso): Should return a result comment.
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
								Exec: "echo",
								Args: []string{
									"hello",
								},
							},
						},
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
			},
		},
	}, nil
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

// Workflow config entry for storing in datastore.
type Workflow struct {
	ID int64 `gae:"$id"`

	// Serialized workflow config proto.
	SerializedWorkflow []byte `gae:",noindex"`
}

// WorkflowProvider provides a workflow config from a project or a run ID.
type WorkflowProvider interface {
	ReadConfigForProject(context.Context, string) (*admin.Workflow, error)
	ReadConfigForRun(context.Context, int64) (*admin.Workflow, error)
}

// LuciConfigWorkflowProvider provides workflow configurations from the Luci-config service.
type LuciConfigWorkflowProvider struct {
}

// ReadConfigForProject reads a workflow config for a project from Luci-config.
func (*LuciConfigWorkflowProvider) ReadConfigForProject(c context.Context, project string) (*admin.Workflow, error) {
	// TODO(emso): Replace this dummy config with one read from luci-config.
	return &admin.Workflow{
		WorkerTopic:    "projects/tricium-dev/topics/worker-completion",
		ServiceAccount: "emso@chromium.org",
		Workers: []*admin.Worker{
			{
				Name:                "Hello_Ubuntu",
				Needs:               tricium.Data_GIT_FILE_DETAILS,
				Provides:            tricium.Data_FILES,
				ProvidesForPlatform: tricium.Platform_UBUNTU,
				RuntimePlatform:     tricium.Platform_UBUNTU,
				Dimensions: []string{
					"pool:default",
					"os:Ubuntu-14.04",
					"cpu:x86",
				},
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
				Deadline: 30,
			},
		},
	}, nil
}

// ReadConfigForRun is not supported by this workflow provider, included to match the interface.
func (*LuciConfigWorkflowProvider) ReadConfigForRun(c context.Context, runID int64) (*admin.Workflow, error) {
	return nil, errors.New("Luci-config workflow provider cannot provide config for run ID")
}

// DatastoreWorkflowConfigProvider provides workflow configurations from Datastore.
type DatastoreWorkflowConfigProvider struct {
}

// ReadConfigForProject is not supported by this workflow provider, included to match the interface.
func (*DatastoreWorkflowConfigProvider) ReadConfigForProject(c context.Context, project string) (*admin.Workflow, error) {
	return nil, errors.New("Datastore workflow provider cannot provide config for project name")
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
