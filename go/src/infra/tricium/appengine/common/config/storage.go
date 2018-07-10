// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"github.com/golang/protobuf/proto"
	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"golang.org/x/net/context"

	"infra/tricium/api/v1"
)

// projectConfig contains a Tricium project config for one config.
//
// The content is stored in text proto format; the string ID is the
// of the project in luci-config.
type projectConfig struct {
	Name     string `gae:"$id"`
	Revision string
	Content  string
}

// serviceConfig is the service config for this tricium instance.
//
// There should be exactly one stored service config at a time,
// and the ID will always be 1.
type serviceConfig struct {
	ID       int64 `gae:"$id"`
	Revision string
	Content  string
}

// GetAllProjectConfigs retrieves stored project configs and their revisions.
func getAllProjectConfigs(c context.Context) (map[string]*tricium.ProjectConfig, error) {
	storedConfigs, err := getStoredProjectConfigs(c)
	if err != nil {
		return nil, err
	}
	configs := map[string]*tricium.ProjectConfig{}
	for _, stored := range storedConfigs {
		config := &tricium.ProjectConfig{}
		if err := proto.UnmarshalText(stored.Content, config); err != nil {
			return nil, errors.Annotate(err, "unmarshaling project %q config with content %v",
				stored.Name, stored.Content).Err()
		}
		configs[stored.Name] = config
	}
	return configs, nil
}

func getStoredProjectConfigRevisions(c context.Context) (map[string]string, error) {
	storedConfigs, err := getStoredProjectConfigs(c)
	if err != nil {
		return nil, err
	}
	revisions := map[string]string{}
	for _, stored := range storedConfigs {
		revisions[stored.Name] = stored.Revision
	}
	return revisions, nil
}

func getStoredProjectConfigs(c context.Context) ([]*projectConfig, error) {
	var storedConfigs []*projectConfig
	err := ds.GetAll(c, ds.NewQuery("projectConfig"), &storedConfigs)
	return storedConfigs, err
}

// GetProjectConfig retrieves one project config by name.
func getProjectConfig(c context.Context, name string) (*tricium.ProjectConfig, error) {
	stored := &projectConfig{Name: name}
	if err := ds.Get(c, stored); err != nil {
		return nil, err
	}
	config := &tricium.ProjectConfig{}
	if err := proto.UnmarshalText(stored.Content, config); err != nil {
		return nil, err
	}
	return config, nil
}

// GetServiceConfig retrieves the stored service config.
func getServiceConfig(c context.Context) (*tricium.ServiceConfig, error) {
	stored, err := getStoredServiceConfig(c)
	if err != nil {
		return nil, err
	}
	config := &tricium.ServiceConfig{}
	err = proto.UnmarshalText(stored.Content, config)
	return config, err
}

func getStoredServiceConfigRevision(c context.Context) (string, error) {
	stored, err := getStoredServiceConfig(c)
	if err == ds.ErrNoSuchEntity {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return stored.Revision, nil
}

func getStoredServiceConfig(c context.Context) (*serviceConfig, error) {
	stored := &serviceConfig{ID: 1}
	err := ds.Get(c, stored)
	//return stored, errors.Annotate(err, "getting stored service config").Err()
	return stored, err
}

// SetAllProjectConfigs stores a set of project configs.
func setAllProjectConfigs(c context.Context, configs map[string]*tricium.ProjectConfig, revisions map[string]string) error {
	for name, config := range configs {
		if err := setProjectConfig(c, name, revisions[name], config); err != nil {
			return err
		}
	}
	return nil
}

// SetProjectConfig stores a project config.
func setProjectConfig(c context.Context, name string, revision string, config *tricium.ProjectConfig) error {
	return ds.Put(c, &projectConfig{
		Name:     name,
		Revision: revision,
		Content:  proto.MarshalTextString(config),
	})
}

// SetServiceConfig set the current service config.
func setServiceConfig(c context.Context, revision string, config *tricium.ServiceConfig) error {
	return ds.Put(c, &serviceConfig{
		ID:       1,
		Revision: revision,
		Content:  proto.MarshalTextString(config),
	})
}

func deleteProjectConfigs(c context.Context, names []string) error {
	var keys []*ds.Key
	for _, name := range names {
		keys = append(keys, ds.NewKey(c, "projectConfig", name, 0, nil))
	}
	return ds.Delete(c, keys)
}
