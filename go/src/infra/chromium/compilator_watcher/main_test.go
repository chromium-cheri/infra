// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"testing"

	bb "infra/chromium/compilator_watcher/internal/bb"
	. "github.com/smartystreets/goconvey/convey"
	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
	//. "go.chromium.org/luci/common/testing/assertions"
	"go.chromium.org/luci/luciexe/exe"
	"google.golang.org/protobuf/types/known/structpb"
)

func strPtr(s string) *string {
	return &s
}

func createInput() *buildbucket_pb.Build {
	build := &buildbucket_pb.Build{}
	build.Output = &buildbucket_pb.Build_Output{
		Properties: &structpb.Struct{},
	}
	return build
}

type reader struct {
	readFn func([]byte) (int, error)
}

func (r reader) Read(p []byte) (n int, err error) {
	return r.readFn(p)
}

func TestLuciEXEMain(t *testing.T) {
	//t.Parallel()

	ctx := context.Background()
	ctx = context.WithValue(ctx, bb.FakeBBClientContextKey, 123)

	Convey("luciEXEMain", t, func() {
		input := createInput()
		sender := exe.BuildSender(func() {})
		Convey("fails if userArgs is empty", func() {
			var userArgs []string
			err := luciEXEMain(ctx, input, userArgs, sender)

			So(err, ShouldNotBeNil)
		})
		Convey("fails if userArgs is missing compilator build ID", func() {
			userArgs := []string{"--get-swarming-trigger-props"}
			err := luciEXEMain(ctx, input, userArgs, sender)

			So(err, ShouldNotBeNil)
		})
		Convey("fails if userArgs is missing phase", func() {
			userArgs := []string{"-compilator-id", "12345"}
			err := luciEXEMain(ctx, input, userArgs, sender)

			So(err, ShouldNotBeNil)
		})

		Convey("passes with successful comp build", func() {
			userArgs := []string{"-compilator-id", "12345", "--get-swarming-trigger-props"}
			err := luciEXEMain(ctx, input, userArgs, sender)

			So(err, ShouldBeNil)
			//So(input.Output.Properties, ShouldResemble, map[string]interface{}{
			//	"compBuildStatus": int(buildbucket_pb.Status_SUCCESS),
			//})
			So(input.Output.Properties, ShouldBeNil)
		})
	})
}
