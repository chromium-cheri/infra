// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package buildbucket

import (
	"context"
	"sort"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"

	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
)

// TestAsMap tests structbuilder-compatibility.
//
// Make sure that we only have keys of a type that structbuilder understands.
//
// We will be more conservative than structbuilder and reject everything that isn't a bool or a string.
//
// Keep the function deterministic by sorting the keys before we check for
// values that have an unsupported type.
func TestAsMap(t *testing.T) {
	t.Parallel()
	zero := Params{}
	zeroMap := zero.AsMap()

	// Keep the function deterministic by sorting the keys before we check for
	// values that have an unsupported type.
	keys := make([]string, 0, len(zeroMap))
	for k := range zeroMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := zeroMap[k]
		switch v := v.(type) {
		case bool, string:
			// do nothing
		default:
			t.Errorf("key %q has value %v with unsupported type %T", k, v, v)
		}
	}
}

// TestScheduleTask tests whether schedule task returns a correct build.
func TestScheduleTask(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockClient := buildbucketpb.NewMockBuildsClient(ctrl)

	Convey("test schedule task", t, func() {
		Convey("nil client", func() {
			_, _, err := ScheduleTask(ctx, nil, CIPDProd, nil, "fake service")
			So(err, ShouldNotBeNil)
			So(err, ShouldErrLike, "client cannot be nil")
		})
		Convey("nil params", func() {
			_, _, err := ScheduleTask(ctx, mockClient, CIPDProd, nil, "fake service")
			So(err, ShouldNotBeNil)
			So(err, ShouldErrLike, "params cannot be nil")
		})
		Convey("audit-rpm", func() {
			params := &Params{
				BuilderName: "audit-rpm",
			}

			req, err := ConstructBBRequest(ctx, params, "fake service", CIPDProd)
			So(err, ShouldBeNil)

			build := &buildbucketpb.Build{
				Id: 1,
				Builder: &buildbucketpb.BuilderID{
					Project: "chromeos",
					Bucket:  "labpack_runner",
					Builder: "audit-rpm",
				},
				Input: &buildbucketpb.Build_Input{},
			}

			mockClient.EXPECT().
				ScheduleBuild(gomock.AssignableToTypeOf(ctx), req).
				Return(build, nil)

			_, bbid, err := ScheduleTask(ctx, mockClient, CIPDProd, params, "fake service")
			So(err, ShouldBeNil)
			So(bbid, ShouldEqual, 1)
		})
	})
}
