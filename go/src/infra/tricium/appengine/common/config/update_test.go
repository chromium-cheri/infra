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

var exampleConfig = map[config.Set]memory.Files{
	"services/app": {
		"service.cfg": `
			platforms {
			  name: UBUNTU
			  dimensions: "pool:tricium"
			  dimensions: "os:Ubuntu"
			  has_runtime: true
			}

			data_details {
			  type: GIT_FILE_DETAILS
			  is_platform_specific: false
			}
			functions {
			  type: ISOLATOR
			  name: "GitFileIsolator"
			  needs: GIT_FILE_DETAILS
			  provides: FILES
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

			swarming_server: "https://chromium-swarm.appspot.com"
			isolate_server: "https://isolateserver.appspot.com"
		`,
	},
	"projects/infra": {
		"app.cfg": `
			acls {
			  role: REQUESTER
			  group: "tricium-infra-requesters"
			}

			service_account: "tricium-dev@appspot.gserviceaccount.com"
			swarming_service_account: "swarming@tricium-dev.iam.gserviceaccount.com"
		`,
	},
	"projects/playground": {
		"app.cfg": `
			acls {
			  role: REQUESTER
			  group: "tricium-playground-requesters"
			}

			selections {
			  function: "GitFileIsolator"
			  platform: UBUNTU
			}

			service_account: "tricium-dev@appspot.gserviceaccount.com"
			swarming_service_account: "swarming@tricium-dev.iam.gserviceaccount.com"
		`,
	},
}

func TestUpdateConfigs(t *testing.T) {
	Convey("Test Environment", t, func() {

		ctx := triciumtest.Context()
		ctx = WithConfigService(ctx, memory.New(exampleConfig))

		So(serviceName(ctx), ShouldEqual, "app")

		Convey("Configs are not present before updating", func() {
			configs, err := getAllProjectConfigs(ctx)
			So(err, ShouldBeNil)
			So(len(configs), ShouldEqual, 0)

			config, err := getServiceConfig(ctx)
			So(err, ShouldNotBeNil)
			So(config, ShouldBeNil)
		})

		Convey("Configs are updated, first time", func() {
			So(UpdateAllConfigs(ctx), ShouldBeNil)
			configs, err := getAllProjectConfigs(ctx)
			So(err, ShouldBeNil)
			So(len(configs), ShouldResemble, 2)
			So(configs["infra"], ShouldNotBeNil)
			So(configs["playground"], ShouldNotBeNil)
			config, err := getServiceConfig(ctx)
			So(err, ShouldBeNil)
			So(config, ShouldNotBeNil)
		})

		Convey("Update set of live project configs", func() {
			// set other project configs
			// update
			// assert that stored versions are updated
			//So(UpdateAllConfigs(ctx), ShouldBeNil)
			//configs, err := getAllProjectConfigs(ctx)
			//So(err, ShouldBeNil)
			//So(len(configs), ShouldResemble, 2)
			//So(deleteProjectConfig(c, []string{"infra"}, ShouldBeNil))
		})
	})
}
