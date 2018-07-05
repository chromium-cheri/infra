// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	//"fmt"
	//"net/http"
	//"time"

	"golang.org/x/net/context"
	"google.golang.org/appengine"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/sync/parallel"
	"go.chromium.org/luci/config"
	//"go.chromium.org/luci/config/validation"

	//"infra/tricium/api/v1"
	"infra/tricium/appengine/common"
)

// UpdateAllConfigs updates Tricium's records of all projects.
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
	err = parallel.FanOutIn(func(taskC chan<- func() error) {
		for _, name := range changed {
			taskC <- func() error {
				// XXX fetch project config then put it in datastore
				_, err := fetchProjectConfig(c, name)
				if err != nil {
					return err
				}
				return nil
			}
		}
	})
	if err != nil {
		return err
	}

	// Delete dead projects.
	var dead []*ds.Key
	for name := range storedRevisions {
		if _, ok := fetchedRevisions[name]; !ok {
			dead = append(dead, ds.NewKey(c, "projectConfig", name, 0, nil))
		}
	}
	return ds.Delete(c, dead)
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

	// Fetch service config from datastore then put it in datastore
	return nil
}

// fetchProjectConfigRevisions fetches a list of project revisions.
//
// This makes a request to the luci-config service. Fetching only
// revisions allows us to specify that we only need metadata in
// the call to GetProjectConfigs, which should be make the fetch faster.
func fetchProjectConfigRevisions(c context.Context) (map[string]string, error) {
	path := serviceName(c) + ".cfg"
	lucicfg := GetConfigService(c)
	configs, err := lucicfg.GetProjectConfigs(c, path, true)
	if err != nil {
		return nil, errors.Annotate(err, "while fetching project configs").Err()
	}
	logging.Infof(c, "Got %d project configs", len(configs))
	revisions := map[string]string{}
	for _, cfg := range configs {
		revisions[cfg.ConfigSet.Project()] = cfg.Revision
	}
	return revisions, nil
}

// fetchProjectConfig fetches one project name.
func fetchProjectConfig(c context.Context, name string) (*config.Config, error) {
	return nil, nil
}

// fetchServiceConfigRevision fetches the current service config revision.
func fetchServiceConfigRevision(c context.Context) (string, error) {
	return "", nil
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

func serviceConfigSetPath(c context.Context) string {
	return "services/" + serviceName(c)
}

func projectConfigSetPath(c context.Context, project string) string {
	return "projects/" + project
}

func serviceName(c context.Context) string {
	if appengine.IsDevAppServer() {
		return common.TriciumDevServer
	}
	return info.AppID(c)
}
