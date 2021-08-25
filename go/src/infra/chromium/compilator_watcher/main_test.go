// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"testing"
	"fmt"

	bb "infra/chromium/compilator_watcher/internal/bb"
	. "github.com/smartystreets/goconvey/convey"
	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
	. "go.chromium.org/luci/common/testing/assertions"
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
	t.Parallel()

	ctx := context.Background()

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
			type swarmingPropsType struct {
				all_test_binaries string
				browser_tests string
			}
			swarmingProps := &structpb.Struct{
				Fields: map[string]*structpb.Value{
					"all_test_binaries": {
						Kind: &structpb.Value_StringValue{
							StringValue: "fhueowahfueoah",
						},
					},
				},
			}

			compBuild := &buildbucket_pb.Build{
				Status: buildbucket_pb.Status_SUCCESS,
				Id: 12345,
				SummaryMarkdown: "",
				Output: &buildbucket_pb.Build_Output{
					Properties: &structpb.Struct{
						Fields: map[string]*structpb.Value{
							"swarming_trigger_properties": {
								Kind: &structpb.Value_StructValue{
									StructValue: swarmingProps,
								},
							},
						},
					},
				},
			}
			expectedSubBuildProps := map[string]*structpb.Value{
				"compBuildId": {
					Kind: &structpb.Value_NumberValue{
						NumberValue: 12345,
					},
				},
				"compBuildSummaryMarkdown": {
					Kind: &structpb.Value_StringValue{
						StringValue: "",
					},
				},
				"compBuildStatus": {
					Kind: &structpb.Value_NumberValue{
						NumberValue: 12,
					},
				},

				"swarming_trigger_properties": {
					Kind: &structpb.Value_StructValue{
						StructValue: swarmingProps,
					},
				},
			}
			expectedOutputProps := &buildbucket_pb.Build_Output{
					Properties: &structpb.Struct{
						Fields: expectedSubBuildProps,
					},
				}

			ctx = context.WithValue(ctx, bb.FakeBBClientContextKey, compBuild)
			userArgs := []string{"-compilator-id", "12345", "--get-swarming-trigger-props"}
			err := luciEXEMain(ctx, input, userArgs, sender)

			So(input.GetOutput(), ShouldResembleProto, expectedOutputProps)
			So(err, ShouldBeNil)
			So(input.Status, ShouldResemble, buildbucket_pb.Status_SUCCESS)
		})
	})
}
