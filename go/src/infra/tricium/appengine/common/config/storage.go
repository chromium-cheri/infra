// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"github.com/golang/protobuf/proto"
	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/sync/parallel"
	"golang.org/x/net/context"

	"infra/tricium/api/v1"
)

// projectConfig contains a Tricium project config for one config.
type projectConfig struct {
	Name     string  `gae:"$id"` // Name is the ID of the project in luci-config.
	Parent   *ds.Key `gae:"$parent"`
	Revision string  // Revision as provided by luci-config.
	Content  []byte  // Content is stored as binary proto format.
}

// serviceConfig is the service config for this tricium instance.
type serviceConfig struct {
	ID       int64   `gae:"$id"` // ID = 1; there should only be one service config.
	Parent   *ds.Key `gae:"$parent"`
	Revision string  // Revision as provided by luci-config.
	Content  []byte  // Content is stored as binary proto format.
}

// By putting all confing entities under one common parent, this makes it so
// that all configs are part of one entity group, so reads of all project
// configs in one query can be strongly consistent. See:
// https://cloud.google.com/appengine/docs/standard/go/datastore/structuring_for_strong_consistency
func rootKey(c context.Context) *ds.Key {
	return ds.NewKey(c, "configRoot", "", 1, nil)
}

// getAllProjectConfigs retrieves stored project configs.
func getAllProjectConfigs(c context.Context) (map[string]*tricium.ProjectConfig, error) {
	var storedConfigs []*projectConfig
	q := ds.NewQuery("projectConfig").Ancestor(rootKey(c))
	if err := ds.GetAll(c, q, &storedConfigs); err != nil {
		return nil, err
	}
	configs := map[string]*tricium.ProjectConfig{}
	for _, stored := range storedConfigs {
		config := &tricium.ProjectConfig{}
		if err := proto.Unmarshal(stored.Content, config); err != nil {
			return nil, errors.Annotate(err, "unmarshaling project %q config with content %v",
				stored.Name, stored.Content).Err()
		}
		configs[stored.Name] = config
	}
	return configs, nil
}

// getStoredProjectConfigRevisions retrieves revisions of project configs.
func getStoredProjectConfigRevisions(c context.Context) (map[string]string, error) {
	var storedConfigs []*projectConfig
	q := ds.NewQuery("projectConfig").Ancestor(rootKey(c))
	if err := ds.GetAll(c, q, &storedConfigs); err != nil {
		return nil, err
	}
	revisions := map[string]string{}
	for _, stored := range storedConfigs {
		revisions[stored.Name] = stored.Revision
	}
	return revisions, nil
}

// getProjectConfig retrieves one project config by name.
func getProjectConfig(c context.Context, name string) (*tricium.ProjectConfig, error) {
	stored := &projectConfig{Name: name, Parent: rootKey(c)}
	if err := ds.Get(c, stored); err != nil {
		return nil, err
	}
	config := &tricium.ProjectConfig{}
	if err := proto.Unmarshal(stored.Content, config); err != nil {
		return nil, err
	}
	return config, nil
}

// getServiceConfig retrieves the stored service config.
func getServiceConfig(c context.Context) (*tricium.ServiceConfig, error) {
	stored := &serviceConfig{ID: 1, Parent: rootKey(c)}
	if err := ds.Get(c, stored); err != nil {
		return nil, err
	}
	config := &tricium.ServiceConfig{}
	err := proto.Unmarshal(stored.Content, config)
	return config, err
}

// getStoredServiceConfigRevision retrieves the revision of the stored service
// config, or empty string if there's no config stored yet.
func getStoredServiceConfigRevision(c context.Context) (string, error) {
	stored := &serviceConfig{ID: 1, Parent: rootKey(c)}
	err := ds.Get(c, stored)
	if err == ds.ErrNoSuchEntity {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return stored.Revision, nil
}

// setAllProjectConfigs stores a set of project configs.
func setAllProjectConfigs(c context.Context, configs map[string]*tricium.ProjectConfig, revisions map[string]string) error {
	return parallel.FanOutIn(func(taskC chan<- func() error) {
		for name, config := range configs {
			// Separate variables for use in the closure below.
			name := name
			config := config
			taskC <- func() error {
				return setProjectConfig(c, name, revisions[name], config)
			}
		}
	})
}

// setProjectConfig stores a project config.
func setProjectConfig(c context.Context, name string, revision string, config *tricium.ProjectConfig) error {
	marshaled, err := proto.Marshal(config)
	if err != nil {
		return err
	}
	return ds.Put(c, &projectConfig{
		Name:     name,
		Parent:   rootKey(c),
		Revision: revision,
		Content:  marshaled,
	})
}

// setServiceConfig set the current service config.
func setServiceConfig(c context.Context, revision string, config *tricium.ServiceConfig) error {
	marshaled, err := proto.Marshal(config)
	if err != nil {
		return err
	}
	return ds.Put(c, &serviceConfig{
		ID:       1,
		Parent:   rootKey(c),
		Revision: revision,
		Content:  marshaled,
	})
}

func deleteProjectConfigs(c context.Context, names []string) error {
	var keys []*ds.Key
	for _, name := range names {
		keys = append(keys, ds.NewKey(c, "projectConfig", name, 0, rootKey(c)))
	}
	return ds.Delete(c, keys)
}
