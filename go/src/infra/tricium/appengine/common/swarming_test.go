// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"testing"

	// "golang.org/x/net/context"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/common/api/swarming/swarming/v1"
	// ds "go.chromium.org/gae/service/datastore"
	// "go.chromium.org/luci/server/auth"
	// "go.chromium.org/luci/server/auth/authtest"
	// "infra/tricium/api/v1"
)

func TestPrivateHelperMethods(t *testing.T) {
	Convey("taskDimensions", t, func() {

		Convey("taskDimensions basic case", func() {
			dims, err := taskDimensions([]string{"k:v", "x:y:z"})
			So(dims, ShouldResemble, []*swarming.SwarmingRpcsStringPair{
				{Key: "k", Value: "v"},
				{Key: "x", Value: "y:z"},
			})
			So(err, ShouldBeNil)
		})

		Convey("taskDimensions with an invalid dimension string", func() {
			dims, err := taskDimensions([]string{"kv"})
			So(dims, ShouldBeNil)
			So(err, ShouldNotBeNil)
		})

		Convey("taskDimensions with empty input", func() {
			dims, err := taskDimensions(nil)
			So(dims, ShouldResemble, []*swarming.SwarmingRpcsStringPair{})
			So(err, ShouldBeNil)
		})
	})
}
