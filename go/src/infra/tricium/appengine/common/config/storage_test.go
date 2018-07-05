// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"infra/tricium/api/v1"
	"infra/tricium/appengine/common/triciumtest"
)

func TestConfigStorage(t *testing.T) {
	Convey("Test Environment", t, func() {
		ctx := triciumtest.Context()

		Convey("Set and get single project config", func() {
			config := &tricium.ProjectConfig{
				ServiceAccount:         "tricium-dev@appspot.gserviceaccount.com",
				SwarmingServiceAccount: "swarming@tricium-dev.iam.gserviceaccount.com",
			}
			So(SetProjectConfig(ctx, "my-project", "version", config), ShouldBeNil)
			result, err := GetProjectConfig(ctx, "my-project")
			So(err, ShouldBeNil)
			So(result, ShouldResemble, config)
		})

		Convey("Set and get multiple project configs", func() {
			configs := map[string]*tricium.ProjectConfig{
				"infra": {
					Repos: []*tricium.RepoDetails{
						{
							Source: &tricium.RepoDetails_GitRepo{
								GitRepo: &tricium.GitRepo{
									Url: "https://repo-host.com/infra",
								},
							},
						},
					},
				},
				"playground": {
					Repos: []*tricium.RepoDetails{
						{
							Source: &tricium.RepoDetails_GitRepo{
								GitRepo: &tricium.GitRepo{
									Url: "https://repo-host.com/playground",
								},
							},
						},
					},
				},
			}
			versions := map[string]string{"infra": "1234", "playground": "2345"}
			So(SetAllProjectConfigs(ctx, configs, versions), ShouldBeNil)
			result, err := GetAllProjectConfigs(ctx)
			So(err, ShouldBeNil)
			So(result, ShouldResemble, configs)
		})

		Convey("Set and get service config", func() {
			config := &tricium.ServiceConfig{
				SwarmingServer: "https://chromium-swarm.appspot.com",
				IsolateServer:  "https://isolateserver.appspot.com",
				Platforms: []*tricium.Platform_Details{
					{
						Name:       platform,
						Dimensions: []string{"pool:Chrome", "os:Ubuntu13.04"},
						HasRuntime: true,
					},
				},
				DataDetails: []*tricium.Data_TypeDetails{
					{
						Type:               tricium.Data_GIT_FILE_DETAILS,
						IsPlatformSpecific: false,
					},
				},
			}
			SetServiceConfig(ctx, "version", config)
			result, err := GetServiceConfig(ctx)
			So(err, ShouldBeNil)
			So(result, ShouldResemble, config)
		})
	})

	Convey("Test Environment with nothing set", t, func() {
		ctx := triciumtest.Context()

		Convey("Get service config when none is set", func() {
			_, err := GetServiceConfig(ctx)
			So(err, ShouldNotBeNil)
		})

		Convey("Get project config when none is set", func() {
			_, err := GetProjectConfig(ctx, "project-name")
			So(err, ShouldNotBeNil)
		})

		Convey("Get all project configs when none are set", func() {
			configs, err := GetAllProjectConfigs(ctx)
			So(configs, ShouldBeEmpty)
			So(err, ShouldBeNil)
		})

	})
}
