// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"fmt"

	"infra/experimental/appengine/buildbucket-viewer/api/settings"

	ccfg "github.com/luci/luci-go/common/config"
	"github.com/luci/luci-go/common/errors"
	log "github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/config"
	"github.com/luci/luci-go/server/config/textproto"

	"github.com/luci/gae/service/info"

	"golang.org/x/net/context"
)

// getSettings loads the settings from the config service.
func getSettings(c context.Context, fallback bool) (*settings.Settings, error) {
	configSet, path := config.CurrentServiceConfigSet(c), "settings.cfg"

	// Fetch configuration from config service.
	var s settings.Settings
	if err := config.Get(c, config.AsService, configSet, path, textproto.Message(&s), nil); err != nil {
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

	// Validate
	if s.BuildbucketHost == "" {
		return nil, errors.New("missing required setting: BuildBucket Host")
	}
	return &s, nil
}

// getProjectConfig loads the settings from the config service.
func getProjectConfig(c context.Context, p ccfg.ProjectName) (*settings.ProjectConfig, error) {
	configSet, path := config.ProjectConfigSet(p), fmt.Sprintf("%s.cfg", info.AppID(c))

	// Fetch configuration from config service.
	var pc settings.ProjectConfig
	if err := config.Get(c, config.AsUser, configSet, path, textproto.Message(&pc), nil); err != nil {
		return nil, errors.Annotate(err).InternalReason("failed to load config path %(path)q from project %(project)q").
			D("path", path).D("configSet", configSet).D("project", p).Err()
	}
	return &pc, nil
}

// getAllProjectConfigs loads the settings from the config service.
func getAllProjectConfigs(c context.Context) (map[ccfg.ProjectName]*settings.ProjectConfig, error) {
	// Get all project configs.
	path := fmt.Sprintf("%s.cfg", info.AppID(c))
	var (
		pcfgs []*settings.ProjectConfig
		metas []*config.Meta
		merr  errors.MultiError
	)

	if err := config.GetAll(c, config.AsUser, config.Project, path, textproto.Slice(&pcfgs), &metas); err != nil {
		switch et := err.(type) {
		case errors.MultiError:
			merr = et // Will selectively load into map in success path.

		default:
			return nil, errors.Annotate(err).Reason("failed to load project configs at %(path)q").
				D("path", path).Err()
		}
	}

	// Load the configurations into the output map. If any config failed to load,
	// log its failure and continue.
	projMap := make(map[ccfg.ProjectName]*settings.ProjectConfig, len(pcfgs))
	for i, pcfg := range pcfgs {
		// Did we get an error loading this particular config?
		if merr != nil && merr[i] != nil {
			log.Fields{
				log.ErrorKey: merr[i],
				"configSet":  metas[i].ConfigSet,
				"path":       metas[i].Path,
			}.Errorf(c, "Failed to load project config (ignoring).")
			continue
		}

		projName, _, _ := config.ParseProjectConfigSet(metas[i].ConfigSet)
		if projName == "" {
			log.Fields{
				"configSet": metas[i].ConfigSet,
			}.Errorf(c, "Failed to parse project name from config set.")
			continue
		}
		projMap[projName] = pcfg
	}

	// Unmarshal each project config. If any fails, we will just ignore it.
	return projMap, nil
}
