// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"fmt"

	"golang.org/x/net/context"

	"github.com/golang/protobuf/proto"
	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/config"
	"go.chromium.org/luci/config/server/cfgclient"
	//"go.chromium.org/luci/config/server/cfgclient/backend"
	"go.chromium.org/luci/config/server/cfgclient/textproto"

	"google.golang.org/appengine"

	"infra/tricium/api/admin/v1"
	"infra/tricium/api/v1"
	"infra/tricium/appengine/common"
)

// ProviderAPI supplies Tricium service and project configs.
//
// For of the functions below, the local dev server will use
// locally checked in config files under "devcfg/".
type ProviderAPI interface {
	// GetServiceConfig loads the service config from luci-config.
	GetServiceConfig(c context.Context) (*tricium.ServiceConfig, error)

	// GetProjectConfig loads one project config for the provided project.
	GetProjectConfig(c context.Context, project string) (*tricium.ProjectConfig, error)

	// GetAllProjectConfigs fetches a map of project names to project configs.
	GetAllProjectConfigs(c context.Context) (map[string]*tricium.ProjectConfig, error)
}

// LuciConfigServer supplies Tricium configs stored in luci-config.
var LuciConfigServer luciConfigServer

type luciConfigServer struct {
}

// GetServiceConfig implements the ProviderAPI.
func (luciConfigServer) GetServiceConfig(c context.Context) (*tricium.ServiceConfig, error) {
	ret := &tricium.ServiceConfig{}
	service := serviceName(c)
	if err := cfgclient.Get(
		c, cfgclient.AsService, config.Set(fmt.Sprintf("services/%s", service)),
		"service.cfg", textproto.Message(ret), nil); err != nil {
		return nil, fmt.Errorf("failed to get service config: %v", err)
	}
	return ret, nil
}

// GetProjectConfig implements the ProviderAPI.
func (luciConfigServer) GetProjectConfig(c context.Context, p string) (*tricium.ProjectConfig, error) {
	ret := &tricium.ProjectConfig{}
	service := serviceName(c)
	if err := cfgclient.Get(
		c, cfgclient.AsService, config.Set(fmt.Sprintf("projects/%s", p)),
		fmt.Sprintf("%s.cfg", service), textproto.Message(ret), nil); err != nil {
		return nil, fmt.Errorf("failed to get project config: %v", err)
	}
	return ret, nil
}

// GetAllProjectConfigs implements the ProviderAPI.
func (luciConfigServer) GetAllProjectConfigs(c context.Context) (map[string]*tricium.ProjectConfig, error) {
	service := serviceName(c)
	// XXX: Related code in https://chromium.googlesource.com/infra/luci/luci-go/+/master/milo/common/config.go
	// does something like:
	// lucicfg := backend.Get(c).GetConfigInterface(c, backend.AsService)
	// configs, err := lucicfg.GetProjectConfigs(c, fmt.Sprintf("%s.cfg", service), false)
	var meta *[]*config.Meta
	var configs *[]*tricium.ProjectConfig
	resolver := textproto.Slice(configs)
	if err := cfgclient.Projects(
		c, cfgclient.AsService, fmt.Sprintf("%s.cfg", service), resolver, meta); err != nil {
		return nil, fmt.Errorf("failed to get all project configs: %v", err)
	}
	if len(*meta) != len(*configs) {
		return nil, fmt.Errorf("config metadata doesn't match config content")
	}
	ret := make(map[string]*tricium.ProjectConfig)
	for i, cfg := range *configs {
		m := *meta
		projectName := m[i].ConfigSet.Project()
		ret[projectName] = cfg
	}
	return ret, nil
}

func serviceName(c context.Context) string {
	if appengine.IsDevAppServer() {
		return common.TriciumDevServer
	}
	return info.AppID(c)
}

// MockProvider mocks the ProviderAPI interface.
//
// Tests using the return values should implement their own mock.
var MockProvider mockProvider

type mockProvider struct{}

// GetServiceConfig is part of the mock ProviderAPI interface.
func (mockProvider) GetServiceConfig(c context.Context) (*tricium.ServiceConfig, error) {
	return &tricium.ServiceConfig{}, nil
}

// GetProjectConfig is part of the mock ProviderAPI interface.
func (mockProvider) GetProjectConfig(c context.Context, p string) (*tricium.ProjectConfig, error) {
	return &tricium.ProjectConfig{}, nil
}

// GetAllProjectConfigs is part of the mock ProviderAPI interface.
func (mockProvider) GetAllProjectConfigs(c context.Context) (map[string]*tricium.ProjectConfig, error) {
	return map[string]*tricium.ProjectConfig{}, nil
}

// Workflow config entry for storing in datastore.
type Workflow struct {
	// The run ID for the workflow.
	ID int64 `gae:"$id"`

	// Serialized workflow config proto.
	SerializedWorkflow []byte `gae:",noindex"`
}

// WorkflowCacheAPI stores generated workflows.
type WorkflowCacheAPI interface {
	// GetWorkflow returns the stored workflow for the provided run ID.
	GetWorkflow(c context.Context, runID int64) (*admin.Workflow, error)
}

// WorkflowCache implements the WorkflowCacheAPI using Datastore.
var WorkflowCache workflowCache

type workflowCache struct {
}

// GetWorkflow implements the WorkflowCacheAPI.
func (workflowCache) GetWorkflow(c context.Context, runID int64) (*admin.Workflow, error) {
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
