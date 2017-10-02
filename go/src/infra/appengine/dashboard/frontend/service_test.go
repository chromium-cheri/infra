// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dashboard

import (
	dashpb "infra/appengine/dashboard/api/dashboard"
	"testing"

	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"
)

func TestGetIncidentLink(t *testing.T) {
	Convey("test compute link", t, func() {
		c := gaetesting.TestingContext()
		dashboardService := &dashboardService{}

		Convey("test anonymous user", func() {
			resp, err := dashboardService.GetIncidentLink(c, &dashpb.GetIncidentLinkRequest{"0.kh5wxqhhu9dx"})
			So(err, ShouldErrLike, "user is not logged in")
			So(resp, ShouldBeNil)
		})

		authState := &authtest.FakeState{
			Identity: "user:jojwang@chromium.com",
		}
		c = auth.WithState(c, authState)
		Convey("non-googler signed in", func() {
			resp, err := dashboardService.GetIncidentLink(c, &dashpb.GetIncidentLinkRequest{"0.kh5wxqhhu9dx"})
			So(err, ShouldErrLike, "user does not have permission to view content")
			So(resp, ShouldBeNil)
		})

		authState.IdentityGroups = []string{authGroup}
		Convey("googler signed in", func() {
			resp, err := dashboardService.GetIncidentLink(c, &dashpb.GetIncidentLinkRequest{"0.kh5wxqhhu9dx"})
			So(resp, ShouldResemble, &dashpb.GetIncidentLinkResponse{"http://a/i/2695189489298440197"})
			So(err, ShouldBeNil)
		})

		Convey("bad request", func() {
			resp, err := dashboardService.GetIncidentLink(c, &dashpb.GetIncidentLinkRequest{})
			So(err, ShouldErrLike, "IncidentId field was empty")
			So(resp, ShouldBeNil)
		})
	})
}
