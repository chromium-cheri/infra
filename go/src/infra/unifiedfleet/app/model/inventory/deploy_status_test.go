// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/appengine/gaetesting"
	. "go.chromium.org/luci/common/testing/assertions"

	ufspb "infra/unifiedfleet/api/v1/models"
)

func mockDeployStatus(id, machine, triggeredBy string) *ufspb.DeployStatus {
	return &ufspb.DeployStatus{
		Id:          id,
		Machine:     machine,
		TriggeredBy: triggeredBy,
	}
}

func TestCreateDeployStatus(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContextWithAppID("go-test")
	deployStat1 := mockDeployStatus("DEADBEEF", "C001001", "googler")
	deployStat2 := mockDeployStatus("", "C001001", "googler")
	deployStat3 := mockDeployStatus("DEADBEEF", "", "googler")
	deployStat4 := mockDeployStatus("DEADBEEF", "C001001", "")
	Convey("CreateDeployStatus", t, func() {
		Convey("Create new DeployStatus", func() {
			resp, err := CreateDeployStatus(ctx, deployStat1)
			So(err, ShouldBeNil)
			So(resp, ShouldResembleProto, deployStat1)
		})
		Convey("Create invalid DeployStatus- missing ID", func() {
			resp, err := CreateDeployStatus(ctx, deployStat2)
			So(err, ShouldNotBeNil)
			So(resp, ShouldBeNil)
		})
		Convey("Create invalid DeployStatus- missing machine", func() {
			resp, err := CreateDeployStatus(ctx, deployStat3)
			So(err, ShouldNotBeNil)
			So(resp, ShouldBeNil)
		})
		Convey("Create invalid DeployStatus- missing TriggeredBy", func() {
			resp, err := CreateDeployStatus(ctx, deployStat4)
			So(err, ShouldNotBeNil)
			So(resp, ShouldBeNil)
		})
	})
}
