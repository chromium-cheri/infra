// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"fmt"

	"infra/experimental/appengine/buildbucket-viewer/api/settings"

	"github.com/luci/luci-go/appengine/gaeconfig"
	"github.com/luci/luci-go/common/config"
	"github.com/luci/luci-go/common/errors"
	log "github.com/luci/luci-go/common/logging"

	"github.com/luci/gae/service/info"

	"github.com/golang/protobuf/proto"
	"golang.org/x/net/context"
)

// getSettings loads the settings from the config service.
func getSettings(c context.Context, fallback bool) (*settings.Settings, error) {
	configSet, path := fmt.Sprintf("services/%s", info.AppID(c)), "settings.cfg"

	// Fetch configuration from config service.
	cfg, err := config.GetConfig(c, configSet, path, false)
	if err != nil {
		if fallback {
			log.Fields{
				log.ErrorKey: err,
				"configSet":  configSet,
				"path":       path,
			}.Errorf(c, "Failed to get application settings; using defaults.")
			return &settings.Settings{}, nil
		}
		return nil, errors.Annotate(err).InternalReason("failed to load settings").
			D("configSet", configSet).D("path", path).Err()
	}

	var s settings.Settings
	if err := proto.UnmarshalText(cfg.Content, &s); err != nil {
		return nil, errors.Annotate(err).InternalReason("failed to unmarshal settings protobuf").Err()
	}

	// Validate
	if s.BuildbucketHost == "" {
		return nil, errors.New("missing required setting: BuildBucket Host")
	}
	return &s, nil
}

// getProjectConfig loads the settings from the config service.
func getProjectConfig(c context.Context, p config.ProjectName) (*settings.ProjectConfig, error) {
	configSet, path := fmt.Sprintf("projects/%s", p), fmt.Sprintf("%s.cfg", info.AppID(c))

	// Fetch configuration from config service.
	cfg, err := config.GetConfig(gaeconfig.WithAuthority(c, gaeconfig.AsUser), configSet, path, false)
	if err != nil {
		return nil, errors.Annotate(err).InternalReason("failed to load config path %(path)q from project %(project)q").
			D("path", path).D("configSet", configSet).D("project", p).Err()
	}
	return loadProjectConfig(cfg)
}

// getAllProjectConfigs loads the settings from the config service.
func getAllProjectConfigs(c context.Context) (map[config.ProjectName]*settings.ProjectConfig, error) {
	// Get all project configs.
	path := fmt.Sprintf("%s.cfg", info.AppID(c))
	projectConfigs, err := config.GetProjectConfigs(gaeconfig.WithAuthority(c, gaeconfig.AsUser), path, false)
	switch errors.Unwrap(err) {
	case nil:
		break

	case config.ErrNoConfig:
		return nil, nil

	default:
		return nil, errors.Annotate(err).InternalReason("failed to load project configs").
			D("path", path).Err()
	}

	// Unmarshal each project config. If any fails, we will just ignore it.
	if len(projectConfigs) == 0 {
		return nil, nil
	}
	pcfgs := make(map[config.ProjectName]*settings.ProjectConfig, len(projectConfigs))
	for _, projectConfig := range projectConfigs {
		pcfg, err := loadProjectConfig(&projectConfig)
		if err != nil {
			log.Fields{
				log.ErrorKey: err,
				"configSet":  projectConfig.ConfigSet,
				"path":       projectConfig.Path,
				"hash":       projectConfig.ContentHash,
			}.Warningf(c, "Failed to load project config.")
			continue
		}
		pcfgs[getProjectFromConfigSet(projectConfig.ConfigSet)] = pcfg
	}
	return pcfgs, nil
}

func loadProjectConfig(cfg *config.Config) (*settings.ProjectConfig, error) {
	var pc settings.ProjectConfig
	if err := proto.UnmarshalText(cfg.Content, &pc); err != nil {
		return nil, errors.Annotate(err).InternalReason("failed to unmarshal project config protobuf").Err()
	}
	return &pc, nil
}

func getProjectFromConfigSet(v string) config.ProjectName {
	if p, ok := trimPrefix(v, "projects/"); ok {
		return config.ProjectName(p)
	}
	return config.ProjectName(v)
}
