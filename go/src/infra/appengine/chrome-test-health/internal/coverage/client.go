// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package coverage

import (
	"context"
	"encoding/json"
	"errors"
	"infra/appengine/chrome-test-health/internal/coverage/entities"

	"cloud.google.com/go/datastore"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/api/iterator"
	"infra/appengine/chrome-test-health/api"
)

var (
	ErrInternalServerError = errors.New("Internal Server Error")
)

type Client struct {
	coverage_v1_ds_client *datastore.Client
	coverage_v2_ds_client *datastore.Client
}

func (c *Client) Init() error {
	ctx := context.Background()
	cov_v1_ds_client, err := datastore.NewClient(ctx, "findit-for-me-staging")
	if err != nil {
		return err
	}
	c.coverage_v1_ds_client = cov_v1_ds_client

	cov_v2_ds_client, err := datastore.NewClient(ctx, "chrome-test-health-staging")
	if err != nil {
		return err
	}
	c.coverage_v2_ds_client = cov_v2_ds_client

	return nil
}

func (c *Client) getProjectConfig(ctx context.Context, finditConfig *entities.FinditConfig, project string) (*api.PostsubmitReportDefaultConfigResponse, error) {
	code_cov_settings := map[string]interface{}{}
	err := json.Unmarshal(finditConfig.CodeCoverageSettings, &code_cov_settings)
	if err != nil {
		logging.Errorf(ctx, "Failed to unmarshall CodeCoverageSettings: %s", err)
		return nil, ErrInternalServerError
	}

	defaultPostSubmitConfig := code_cov_settings["default_postsubmit_report_config"]
	if defaultPostSubmitConfig == nil {
		logging.Errorf(ctx, "Missing default_postsubmit_report_config from FinditConfig")
		return nil, ErrInternalServerError
	}

	projectConfig := defaultPostSubmitConfig.(map[string]interface{})[project]
	if projectConfig == nil {
		logging.Errorf(ctx, "Missing config for project %s", project)
		return nil, ErrInternalServerError
	}
	projectConfig = projectConfig.(map[string]interface{})

	return &api.PostsubmitReportDefaultConfigResponse{
		Host:     projectConfig.(map[string]interface{})["host"].(string),
		Platform: projectConfig.(map[string]interface{})["platform"].(string),
		Project:  projectConfig.(map[string]interface{})["project"].(string),
		Ref:      projectConfig.(map[string]interface{})["ref"].(string),
	}, nil
}

func (c *Client) PostsubmitReportDefaultConfig(ctx context.Context, req *api.PostsubmitReportDefaultConfigRequest) (*api.PostsubmitReportDefaultConfigResponse, error) {
	project := req.Project

	finditConfigRoot := entities.FinditConfigRoot{}
	query := datastore.NewQuery("FinditConfigRoot")
	finditConfigRootKey, err := c.coverage_v1_ds_client.Run(ctx, query).Next(&finditConfigRoot)
	if err != nil {
		if err == iterator.Done {
			logging.Errorf(ctx, "FinditConfigRoot doesn't exist: %s", err)
			return nil, ErrInternalServerError
		}
		logging.Errorf(ctx, "Error fetching FinditConfigRoot: %s", err)
		return nil, ErrInternalServerError
	}

	finditConfigKey := datastore.IDKey("FinditConfig", int64(finditConfigRoot.Current), finditConfigRootKey)
	finditConfig := entities.FinditConfig{}
	err = c.coverage_v1_ds_client.Get(ctx, finditConfigKey, &finditConfig)
	if err != nil {
		logging.Errorf(ctx, "Error fetching FinditConfig: %s", err)
		return nil, ErrInternalServerError
	}

	return c.getProjectConfig(ctx, &finditConfig, project)
}
