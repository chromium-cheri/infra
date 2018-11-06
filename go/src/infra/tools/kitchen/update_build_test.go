// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"testing"

	"github.com/golang/mock/gomock"
	"golang.org/x/net/context"

	"go.chromium.org/luci/buildbucket/proto"

	. "github.com/smartystreets/goconvey/convey"
	. "go.chromium.org/luci/common/testing/assertions"
)

func TestBuildUpdater(t *testing.T) {
	t.Parallel()

	Convey(`BuildUpdater`, t, func(c C) {
		ctx := context.Background()

		requests := make(chan *buildbucketpb.UpdateBuildRequest)

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		client := buildbucketpb.NewMockBuildsClient(ctrl)

		req1 := &buildbucketpb.UpdateBuildRequest{}
		req2 := &buildbucketpb.UpdateBuildRequest{}
		res := &buildbucketpb.Build{}

		done := make(chan error)
		updater := func() {
			done <- runBuildUpdater(ctx, client, requests)
		}

		Convey("two successful requests", func() {
			gomock.InOrder(
				client.EXPECT().UpdateBuild(ctx, req1).Return(res, nil),
				client.EXPECT().UpdateBuild(ctx, req2).MaxTimes(2).Return(res, nil),
			)

			go updater()

			requests <- req1
			requests <- req2
			close(requests)
			So(<-done, ShouldBeNil)
		})

		Convey("first failed, second succeeded", func() {
			gomock.InOrder(
				client.EXPECT().UpdateBuild(ctx, req1).Return(nil, fmt.Errorf("error")),
				client.EXPECT().UpdateBuild(ctx, req2).MaxTimes(2).Return(res, nil),
			)

			go updater()

			requests <- req1
			requests <- req2
			close(requests)
			So(<-done, ShouldBeNil)
		})

		Convey("first succeeded, second failed", func() {
			gomock.InOrder(
				client.EXPECT().UpdateBuild(ctx, req1).Return(res, nil),
				client.EXPECT().UpdateBuild(ctx, req2).MaxTimes(2).Return(res, fmt.Errorf("fatal")),
			)

			go updater()

			requests <- req1
			requests <- req2
			close(requests)
			So(<-done, ShouldErrLike, "fatal")
		})
	})
}
