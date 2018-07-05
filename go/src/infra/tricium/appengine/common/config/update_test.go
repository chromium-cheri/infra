// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"testing"

	"go.chromium.org/luci/config"
	"go.chromium.org/luci/config/impl/memory"

	. "github.com/smartystreets/goconvey/convey"

	"infra/tricium/appengine/common/triciumtest"
)

var exampleConfig map[config.Set]memory.Files = map[config.Set]memory.Files{
	"services/tricium-dev": {
		"service.cfg": `
			platforms {
			  name: UBUNTU
			  dimensions: "pool:tricium"
			  dimensions: "os:Ubuntu"
			  dimensions: "cpu:x86"
			  has_runtime: true
			}

			data_details {
			  type: GIT_FILE_DETAILS
			  is_platform_specific: false
			}

			data_details {
			  type: RESULTS
			  is_platform_specific: true
			}

			functions {
			  type: ISOLATOR
			  name: "GitFileIsolator"
			  needs: GIT_FILE_DETAILS
			  provides: FILES
			  owner: "qyearsley@chromium.org"
			  monorail_component: "Infra>CodeAnalysis"
			  impls {
			    runtime_platform: UBUNTU
			    provides_for_platform: UBUNTU
			    cmd {
			      exec: "isolator"
			      args: "--output=${ISOLATED_OUTDIR}"
			    }
			    deadline: 900
			    cipd_packages {
			      package_name: "infra/tricium/function/git-file-isolator"
			      path: "."
			      version: "live"
			    }
			  }
			}
			functions {
			  type: ANALYZER
			  name: "Spacey"
			  needs: FILES
			  provides: RESULTS
			  owner: "qyearsley@chromium.org"
			  monorail_component: "Infra>CodeAnalysis"
			  impls {
			    runtime_platform: UBUNTU
			    provides_for_platform: UBUNTU
			    cmd {
			      exec: "spacey"
			      args: "--output=${ISOLATED_OUTDIR}"
			    }
			    deadline: 900
			    cipd_packages {
			      package_name: "infra/tricium/function/spacey"
			      path: "."
			      version: "live"
			    }
			  }
			}

			swarming_server: "https://chromium-swarm.appspot.com"
			isolate_server: "https://isolateserver.appspot.com"
		`,
	},
	"projects/infra": {
		"tricium-dev.cfg": ``,
	},
}

func TestUpdateConfigs(t *testing.T) {
	Convey("Test Environment", t, func() {

		ctx := triciumtest.Context()
		ctx = WithConfigService(ctx, memory.New(exampleConfig))

		Convey("Configs are not present before updating", func() {
			configs, err := GetAllProjectConfigs(ctx)
			So(err, ShouldBeNil)
			So(len(configs), ShouldEqual, 0)

			config, err := GetServiceConfig(ctx)
			So(err, ShouldNotBeNil)
			So(config, ShouldBeNil)
		})

		Convey("Update runs without error", func() {
			So(UpdateAllConfigs(ctx), ShouldBeNil)
		})

		Convey("Configs are updated, first time", func() {
			configs, err := GetAllProjectConfigs(ctx)
			So(err, ShouldBeNil)
			So(len(configs), ShouldEqual, 1)

			config, err := GetServiceConfig(ctx)
			So(err, ShouldBeNil)
			So(config, ShouldNotBeNil)
		})

		Convey("Update set of live project configs", func() {
		})
	})
}
