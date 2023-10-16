// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package coverage

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"infra/appengine/chrome-test-health/api"
	"infra/appengine/chrome-test-health/internal/coverage/entities"
	"infra/appengine/chrome-test-health/internal/coverage/mocks"
)

func getFakeFinditConfig() *entities.FinditConfig {
	fakeSettingsData := []byte(`
{
	"default_postsubmit_report_config": {
		"fuchsia": {
			"project": "fuchsia",
			"platform": "fuchsia",
			"host": "fuchsia.googlesource.com",
			"ref": "refs/heads/main"
		},
		"chromium": {
			"project": "chromium/src",
			"platform": "linux",
			"host": "chromium.googlesource.com",
			"ref": "refs/heads/main"
		},
		"cros": {
			"project": "chromiumos/platform2",
			"platform": "cros",
			"host": "chromium.googlesource.com",
			"ref": "refs/heads/main"
		}
	}
}`)

	return &entities.FinditConfig{
		CodeCoverageSettings: fakeSettingsData,
	}
}

func getFakeFinditConfigWithoutAnyProject() *entities.FinditConfig {
	fakeSettingsData := []byte(`
{
	"default_postsubmit_report_config": {}
}`)

	return &entities.FinditConfig{
		CodeCoverageSettings: fakeSettingsData,
	}
}

func TestGetProjectConfig(t *testing.T) {
	t.Parallel()
	Convey(`Should have valid "FinditConfig" entity`, t, func() {
		client := Client{}
		ctx := context.Background()
		Convey(`Invalid "CodeCoverageSettings" JSON`, func() {
			fakeFinditConfig := entities.FinditConfig{
				CodeCoverageSettings: []byte(""),
			}
			config := &api.GetProjectDefaultConfigResponse{}
			err := client.getProjectConfig(ctx, &fakeFinditConfig, "chromium", config)
			So(config, ShouldResemble, &api.GetProjectDefaultConfigResponse{})
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, ErrInternalServerError)
		})
		Convey(`Missing "default_postsubmit_report_config" property`, func() {
			fakeFinditConfig := entities.FinditConfig{
				CodeCoverageSettings: []byte("{}"),
			}
			config := &api.GetProjectDefaultConfigResponse{}
			err := client.getProjectConfig(ctx, &fakeFinditConfig, "chromium", config)
			So(config, ShouldResemble, &api.GetProjectDefaultConfigResponse{})
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, ErrInternalServerError)
		})
		Convey(`Missing project from "default_postsubmit_report_config" property`, func() {
			fakeFinditConfig := getFakeFinditConfigWithoutAnyProject()
			config := &api.GetProjectDefaultConfigResponse{}
			err := client.getProjectConfig(ctx, fakeFinditConfig, "chromium", config)
			So(config, ShouldResemble, &api.GetProjectDefaultConfigResponse{})
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, ErrInternalServerError)
		})
		Convey(`Valid "FinditConfig" entity`, func() {
			fakeFinditConfig := getFakeFinditConfig()
			config := &api.GetProjectDefaultConfigResponse{}
			err := client.getProjectConfig(ctx, fakeFinditConfig, "chromium", config)
			So(config, ShouldResemble, &api.GetProjectDefaultConfigResponse{
				GitilesHost:    "chromium.googlesource.com",
				GitilesProject: "chromium/src",
				GitilesRef:     "refs/heads/main",
			})
			So(err, ShouldBeNil)
		})
	})
}

func TestGetPlatformOptions(t *testing.T) {
	Convey(`Should get platform configurations`, t, func() {
		client := Client{
			coverageV1DsClient: mocks.MockDataStoreClient{},
		}
		ctx := context.Background()
		Convey(`Invalid "CodeCoverageSettings" JSON`, func() {
			fakeFinditConfig := &entities.FinditConfig{
				CodeCoverageSettings: []byte(""),
			}
			config := &api.GetProjectDefaultConfigResponse{}
			err := client.getPlatformOptions(ctx, "chromium", "chromium.googlesource.com",
				"chromium", fakeFinditConfig, config)
			So(config, ShouldResemble, &api.GetProjectDefaultConfigResponse{})
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, ErrInternalServerError)
		})

		Convey(`Missing "postsubmit_platform_info_map" property`, func() {
			fakeFinditConfig := &entities.FinditConfig{
				CodeCoverageSettings: []byte("{}"),
			}
			config := &api.GetProjectDefaultConfigResponse{}
			err := client.getPlatformOptions(ctx, "chromium", "chromium.googlesource.com",
				"chromium", fakeFinditConfig, config)
			So(config, ShouldResemble, &api.GetProjectDefaultConfigResponse{})
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, ErrInternalServerError)
		})

		Convey(`FinditConfig has platform options`, func() {
			finditConfig := &entities.FinditConfig{}
			finditConfig.Get(ctx, client.coverageV1DsClient)
			config := &api.GetProjectDefaultConfigResponse{}
			err := client.getPlatformOptions(ctx, "chromium", "chromium.googlesource.com",
				"chromium/src", finditConfig, config)
			So(err, ShouldBeNil)
			So(config.PlatformConfig, ShouldHaveLength, 1)
		})
	})

}

func TestGetModifiedBuilder(t *testing.T) {
	t.Parallel()
	Convey(`Should be able to modify builder based on field unitTestsOnly`, t, func() {
		client := Client{}
		Convey(`Field unitTestsOnly is set to true`, func() {
			unitTestsOnly := true
			modifiedBuilder := client.getModifedBuilder("builder", &unitTestsOnly)
			So(modifiedBuilder, ShouldEqual, "builder_unit")
		})
		Convey(`Field unitTestsOnly is set to false`, func() {
			unitTestsOnly := false
			modifiedBuilder := client.getModifedBuilder("builder", &unitTestsOnly)
			So(modifiedBuilder, ShouldEqual, "builder")
		})
		Convey(`Field unitTestsOnly is not provided`, func() {
			modifiedBuilder := client.getModifedBuilder("builder", nil)
			So(modifiedBuilder, ShouldEqual, "builder")
		})
	})
}

func TestGetProjectDefaultConfig(t *testing.T) {
	t.Parallel()
	Convey(`Should get project's default configuration`, t, func() {
		client := Client{}
		ctx := context.Background()
		client.coverageV1DsClient = mocks.MockDataStoreClient{}
		req := api.GetProjectDefaultConfigRequest{
			LuciProject: "chromium",
		}
		res, err := client.GetProjectDefaultConfig(ctx, &req)
		So(err, ShouldBeNil)
		So(res.GitilesHost, ShouldEqual, "chromium.googlesource.com")
		So(res.GitilesProject, ShouldEqual, "chromium/src")
		So(res.GitilesRef, ShouldEqual, "refs/heads/main")
		So(res.PlatformConfig, ShouldHaveLength, 1)
	})
}

func TestGetCoverageSummary(t *testing.T) {
	t.Parallel()
	Convey(`Should get summary data`, t, func() {
		client := Client{}
		ctx := context.Background()
		client.coverageV1DsClient = mocks.MockDataStoreClient{}
		req := api.GetCoverageSummaryRequest{
			GitilesHost:     "chromium.googlesource.com",
			GitilesProject:  "chromium/src",
			GitilesRef:      "refs/heads/main",
			GitilesRevision: "03d4e64771cbc97f3ca5e4bbe85490d7cf909a0a",
			Path:            "//",
			UnitTestsOnly:   false,
			Bucket:          "ci",
			Builder:         "linux-code-coverage",
		}
		Convey(`for components`, func() {
			req.Components = []string{"C1", "C2>C3"}
			req.Path = ""
			res, err := client.GetCoverageSummary(ctx, &req)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res.Summary, ShouldHaveLength, 2)
		})
		Convey(`with valid params`, func() {
			res, err := client.GetCoverageSummary(ctx, &req)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res.Summary, ShouldNotBeEmpty)
		})
		Convey(`with no matching entity in datastore`, func() {
			req.Bucket = "random"
			res, err := client.GetCoverageSummary(ctx, &req)
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, ErrInternalServerError)
			So(res, ShouldBeNil)
		})
		Convey(`with malformed data`, func() {
			req.Bucket = "malformed_json"
			res, err := client.GetCoverageSummary(ctx, &req)
			So(err, ShouldNotBeNil)
			So(err, ShouldResemble, ErrInternalServerError)
			So(res, ShouldBeNil)
		})
	})
}
