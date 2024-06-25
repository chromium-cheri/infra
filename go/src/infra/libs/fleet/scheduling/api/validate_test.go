// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package api

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"

	. "go.chromium.org/luci/common/testing/assertions"
)

func TestValidate_ScheduleTaskRequest(t *testing.T) {
	Convey("ScheduleTaskRequest Validate", t, func() {
		Convey("Valid request - successful path", func() {
			req := &ScheduleTaskRequest{
				Config: &Config{
					Backend: &Config_SchedukeBackend_{
						SchedukeBackend: &Config_SchedukeBackend{
							Pool: "test-pool",
						},
					},
				},
				DeviceName: "foo-device",
				BuildbucketRequest: &buildbucketpb.ScheduleBuildRequest{
					RequestId: "bar-request",
				},
			}
			err := req.Validate()
			So(err, ShouldBeNil)
		})
		Convey("Invalid request - empty request", func() {
			req := &ScheduleTaskRequest{}
			err := req.Validate()
			So(err, ShouldNotBeNil)
			So(err, ShouldErrLike, "invalid argument: no config found")
		})
		Convey("Invalid request - empty SchedukeBackend", func() {
			req := &ScheduleTaskRequest{
				Config:     &Config{},
				DeviceName: "foo-device",
				BuildbucketRequest: &buildbucketpb.ScheduleBuildRequest{
					RequestId: "bar-request",
				},
			}
			err := req.Validate()
			So(err, ShouldNotBeNil)
			So(err, ShouldErrLike, "invalid argument: bad backend: want scheduke backend")
		})
		Convey("Invalid request - empty BB request", func() {
			req := &ScheduleTaskRequest{
				Config: &Config{
					Backend: &Config_SchedukeBackend_{
						SchedukeBackend: &Config_SchedukeBackend{
							Pool: "test-pool",
						},
					},
				},
				DeviceName: "foo-device",
			}
			err := req.Validate()
			So(err, ShouldNotBeNil)
			So(err, ShouldErrLike, "invalid argument: no BB request")
		})
		Convey("Invalid request - empty device name", func() {
			req := &ScheduleTaskRequest{
				Config: &Config{
					Backend: &Config_SchedukeBackend_{
						SchedukeBackend: &Config_SchedukeBackend{
							Pool: "test-pool",
						},
					},
				},
				BuildbucketRequest: &buildbucketpb.ScheduleBuildRequest{
					RequestId: "bar-request",
				},
			}
			err := req.Validate()
			So(err, ShouldNotBeNil)
			So(err, ShouldErrLike, "invalid format: no device name")
		})
	})
}

func TestValidate_CancelTasksRequest(t *testing.T) {
	Convey("CancelTasksRequest Validate", t, func() {
		Convey("Valid request - successful path", func() {
			req := &CancelTasksRequest{
				TaskIds: []string{"foo", "bar"},
			}
			err := req.Validate()
			So(err, ShouldBeNil)
		})
		Convey("Invalid request - no task IDs", func() {
			req := &CancelTasksRequest{}
			err := req.Validate()
			So(err, ShouldNotBeNil)
			So(err, ShouldErrLike, "invalid argument: no task IDs")
		})
	})
}

func TestValidate_ShouldUseDMRequest(t *testing.T) {
	Convey("ShouldUseDMRequest Validate", t, func() {
		Convey("Valid request - successful path", func() {
			req := &ShouldUseDMRequest{
				Config: &Config{
					Backend: &Config_SchedukeBackend_{
						SchedukeBackend: &Config_SchedukeBackend{
							Pool: "test-pool",
						},
					},
				},
			}
			err := req.Validate()
			So(err, ShouldBeNil)
		})
		Convey("Invalid request - no pool", func() {
			req := &ShouldUseDMRequest{
				Config: &Config{
					Backend: &Config_SchedukeBackend_{
						SchedukeBackend: &Config_SchedukeBackend{},
					},
				},
			}
			err := req.Validate()
			So(err, ShouldNotBeNil)
			So(err, ShouldErrLike, "invalid argument: no pool")
		})
	})
}
