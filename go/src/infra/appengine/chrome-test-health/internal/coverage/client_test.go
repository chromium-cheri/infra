// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package coverage

import (
	"context"
	"infra/appengine/chrome-test-health/api"
	"infra/appengine/chrome-test-health/internal/coverage/entities"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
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
		},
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
	Convey("Invalid CodeCoverageSettings JSON", t, func() {
		client := Client{}
		fakeFinditConfig := entities.FinditConfig{
			CodeCoverageSettings: []byte(""),
		}
		ctx := context.Background()
		response, err := client.getProjectConfig(ctx, &fakeFinditConfig, "chromium")
		So(response, ShouldBeNil)
		So(err, ShouldNotBeNil)
		So(err, ShouldResemble, ErrInternalServerError)
	})
	Convey("missing default_postsubmit_report_config", t, func() {
		client := Client{}
		fakeFinditConfig := entities.FinditConfig{
			CodeCoverageSettings: []byte("{}"),
		}
		ctx := context.Background()
		response, err := client.getProjectConfig(ctx, &fakeFinditConfig, "chromium")
		So(response, ShouldBeNil)
		So(err, ShouldNotBeNil)
		So(err, ShouldResemble, ErrInternalServerError)
	})
	Convey("missing project from default_postsubmit_report_config", t, func() {
		client := Client{}
		fakeFinditConfig := getFakeFinditConfigWithoutAnyProject()
		ctx := context.Background()
		response, err := client.getProjectConfig(ctx, fakeFinditConfig, "chromium")
		So(response, ShouldBeNil)
		So(err, ShouldNotBeNil)
		So(err, ShouldResemble, ErrInternalServerError)
	})
	Convey("Valid finditConfig", t, func() {
		client := Client{}
		fakeFinditConfig := getFakeFinditConfig()
		ctx := context.Background()
		var response *api.PostsubmitReportDefaultConfigResponse
		response, err := client.getProjectConfig(ctx, fakeFinditConfig, "chromium")
		So(response, ShouldResemble, &api.PostsubmitReportDefaultConfigResponse{
			Host:     "chromium.googlesource.com",
			Platform: "linux",
			Project:  "chromium/src",
			Ref:      "refs/heads/main",
		})
		So(err, ShouldBeNil)
	})
}
