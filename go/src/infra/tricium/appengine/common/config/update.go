// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"github.com/golang/protobuf/proto"
	"golang.org/x/net/context"
	"google.golang.org/appengine"

	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/sync/parallel"
	"go.chromium.org/luci/config"

	"infra/tricium/api/v1"
	"infra/tricium/appengine/common"
)

// UpdateAllConfigs updates all configs.
//
// This includes updating and removing project configs
// when necessary and updating the service config if necessary.
func UpdateAllConfigs(c context.Context) error {
	return parallel.FanOutIn(func(taskC chan<- func() error) {
		taskC <- func() error {
			return updateAllProjectConfigs(c)
		}
		taskC <- func() error {
			return updateServiceConfig(c)
		}
	})
}

func updateAllProjectConfigs(c context.Context) error {
	// List projects to update.
	fetchedRevisions, err := fetchProjectConfigRevisions(c)
	if err != nil {
		return err
	}

	storedRevisions, err := getStoredProjectConfigRevisions(c)
	if err != nil {
		return err
	}
	var changed []string
	for name, revision := range fetchedRevisions {
		storedRevision := storedRevisions[name]
		if revision != storedRevision {
			changed = append(changed, name)
		}
	}

	// Update changed projects in parallel.
	if err = parallel.FanOutIn(func(taskC chan<- func() error) {
		for _, name := range changed {
			name := name
			taskC <- func() error {
				return updateProjectConfig(c, name)
			}
		}
	}); err != nil {
		return err
	}

	// Delete dead projects.
	var dead []string
	for name := range storedRevisions {
		if _, ok := fetchedRevisions[name]; !ok {
			dead = append(dead, name)
		}
	}
	return deleteProjectConfigs(c, dead)
}

// getChangedProjectConfigs lists projects that need to be updated.
func updateProjectConfig(c context.Context, name string) error {
	pc, revision, err := fetchProjectConfig(c, name)
	if err != nil {
		return err
	}
	return setProjectConfig(c, name, revision, pc)
}

func updateServiceConfig(c context.Context) error {
	fetchedRevision, err := fetchServiceConfigRevision(c)
	if err != nil {
		return err
	}
	storedRevision, err := getStoredServiceConfigRevision(c)
	if err != nil {
		return err
	}
	if fetchedRevision == storedRevision {
		return nil
	}
	sc, revision, err := fetchServiceConfig(c)
	if err != nil {
		return err
	}
	return setServiceConfig(c, revision, sc)
}

// fetchProjectConfigRevisions fetches a list of project revisions.
//
// This makes a request to the luci-config service. Fetching only
// revisions allows us to specify that we only need metadata in
// the call to GetProjectConfigs, which should be make the fetch faster.
func fetchProjectConfigRevisions(c context.Context) (map[string]string, error) {
	lucicfg := GetConfigService(c)
	cfgs, err := lucicfg.GetProjectConfigs(c, serviceName(c)+".cfg", true)
	if err != nil {
		return nil, errors.Annotate(err, "while fetching project config revisions").Err()
	}
	logging.Infof(c, "Got %d project configs", len(cfgs))
	revisions := map[string]string{}
	for _, cfg := range cfgs {
		revisions[cfg.ConfigSet.Project()] = cfg.Revision
	}
	return revisions, nil
}

// fetchProjectConfig fetches a single project config.
func fetchProjectConfig(c context.Context, name string) (*tricium.ProjectConfig, string, error) {
	set := config.ProjectSet(name)
	cfg, err := fetchConfig(c, set, serviceName(c)+".cfg", false)
	if err != nil {
		return nil, "", errors.Annotate(err, "fetching config; set %q", set).Err()
	}
	pc := &tricium.ProjectConfig{}

	if err := proto.UnmarshalText(cfg.Content, pc); err != nil {
		return nil, "", errors.Annotate(err, "unmarshaling config; set %q", set).Err()
	}
	return pc, cfg.Revision, nil
}

func fetchServiceConfigRevision(c context.Context) (string, error) {
	set := config.ServiceSet(serviceName(c))
	cfg, err := fetchConfig(c, set, "service.cfg", true)
	if err != nil {
		return "", errors.Annotate(err, "fetching config revision; set %q", set).Err()
	}
	return cfg.Revision, nil
}

func fetchServiceConfig(c context.Context) (*tricium.ServiceConfig, string, error) {
	set := config.ServiceSet(serviceName(c))
	cfg, err := fetchConfig(c, set, "service.cfg", false)
	if err != nil {
		return nil, "", errors.Annotate(err, "fetching config; set %q").Err()
	}
	sc := &tricium.ServiceConfig{}
	if err := proto.UnmarshalText(cfg.Content, sc); err != nil {
		return nil, "", errors.Annotate(err, "unmarshaling config; set %q").Err()
	}
	return sc, cfg.Revision, nil
}

func fetchConfig(c context.Context, set config.Set, path string, metaOnly bool) (*config.Config, error) {
	lucicfg := GetConfigService(c)
	return lucicfg.GetConfig(c, set, path, metaOnly)
}

var configInterfaceKey = "configInterface"

// WithConfigService sets a config interface in the context.
func WithConfigService(c context.Context, iface config.Interface) context.Context {
	return context.WithValue(c, &configInterfaceKey, iface)
}

// GetConfigService returns an Interface based on the provided context values.
func GetConfigService(c context.Context) config.Interface {
	if iface, ok := c.Value(&configInterfaceKey).(config.Interface); ok {
		return iface
	}
	return nil
}

func serviceName(c context.Context) string {
	if appengine.IsDevAppServer() {
		return common.TriciumDevServer
	}
	return info.AppID(c)
}
