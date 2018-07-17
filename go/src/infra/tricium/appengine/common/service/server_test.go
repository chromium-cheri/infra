// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package service

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	ds "go.chromium.org/gae/service/datastore"

	"infra/tricium/appengine/common/track"
	"infra/tricium/appengine/common/triciumtest"
)

func TestHelperFunctions(t *testing.T) {
	Convey("Test Environment", t, func() {
		ctx := triciumtest.Context()

		So(ds.Put(ctx, &track.AnalyzeRequest{
			ID:            123,
			Project:       "my-luci-config-project-id",
			GitURL:        "http://my-gerrit.com/my-project",
			GitRef:        "refs/changes/97/597/2",
			Paths:         []string{"README.md"},
			GerritProject: "my-project",
			GerritChange:  "my-project~master~I8473b95934b5732ac55d26311a706c9c2bde9940",
		}), ShouldBeNil)

		So(ds.Put(ctx, &track.AnalyzeRequest{
			ID:      321,
			Project: "another-luci-config-project-id",
			GitURL:  "http://my-nongerrit.com/repo-url",
			GitRef:  "refs/foo",
			Paths:   []string{"README.md"},
		}), ShouldBeNil)

		Convey("Swarming tags include Gerrit details for Gerrit requests", func() {
			So(swarmingTags(ctx, "Spacey_UBUNTU", 123), ShouldResemble, []string{
				"function:Spacey",
				"platform:UBUNTU",
				"run_id:123",
				"tricium:1",
				"gerrit_project:my-project",
				"gerrit_change:my-project~master~I8473b95934b5732ac55d26311a706c9c2bde9940",
				"gerrit_cl_number:597",
				"gerrit_patch_set:2",
			})

		})

		Convey("Swarming tags omit Gerrit details for non-Gerrit requests", func() {
			So(swarmingTags(ctx, "Pylint_UBUNTU", 321), ShouldResemble, []string{
				"function:Pylint",
				"platform:UBUNTU",
				"run_id:321",
				"tricium:1",
			})

		})

		Convey("Swarming tags omit Gerrit details if run not found", func() {
			So(swarmingTags(ctx, "Spacey_UBUNTU", 789), ShouldResemble, []string{
				"function:Spacey",
				"platform:UBUNTU",
				"run_id:789",
				"tricium:1",
			})
		})

		Convey("Swarming tags are nil for invalid worker names", func() {
			So(swarmingTags(ctx, "invalidworker", 1), ShouldBeNil)
		})
	})
}
