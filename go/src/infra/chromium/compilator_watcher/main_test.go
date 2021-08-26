// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
	. "go.chromium.org/luci/common/testing/assertions"
	"go.chromium.org/luci/luciexe/exe"
	"google.golang.org/protobuf/types/known/structpb"
	bb "infra/chromium/compilator_watcher/internal/bb"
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

func getSteps(step_names []string) []*buildbucket_pb.Step {
	var steps []*buildbucket_pb.Step
	for i := 0; i < len(step_names); i++ {
		s := &buildbucket_pb.Step{Name: step_names[i]}
		steps = append(steps, s)
	}
	return steps
}

func TestLuciEXEMain(t *testing.T) {
	t.Parallel()

	Convey("luciEXEMain", t, func() {
		ctx := context.Background()
		input := createInput()
		sender := exe.BuildSender(func() {})

		swarmingProps := &structpb.Struct{
			Fields: map[string]*structpb.Value{
				"all_test_binaries": {
					Kind: &structpb.Value_StringValue{
						StringValue: "fhueowahfueoah",
					},
				},
				"browser_tests": {
					Kind: &structpb.Value_StringValue{
						StringValue: "fhuf8eaj9f0eja90eowahfueoah",
					},
				},
			},
		}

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
		Convey("sets Status_SUCCESS to input build even when compilator build fails", func() {
			compBuild := &buildbucket_pb.Build{
				Status:          buildbucket_pb.Status_FAILURE,
				Id:              12345,
				SummaryMarkdown: "Test failure",
				Output: &buildbucket_pb.Build_Output{
					Properties: &structpb.Struct{},
				},
			}
			userArgs := []string{"-compilator-id", "12345", "--get-swarming-trigger-props"}
			ctx = context.WithValue(ctx, bb.FakeBBClientContextKey, compBuild)
			err := luciEXEMain(ctx, input, userArgs, sender)

			So(err, ShouldBeNil)
			So(input.Status, ShouldResemble, buildbucket_pb.Status_SUCCESS)
			expectedSubBuildProps := map[string]*structpb.Value{
				"compBuildSummaryMarkdown": {
					Kind: &structpb.Value_StringValue{
						StringValue: "Test failure",
					},
				},
				"compBuildStatus": {
					Kind: &structpb.Value_NumberValue{
						NumberValue: 20,
					},
				},
			}
			expectedOutputProps := &buildbucket_pb.Build_Output{
				Properties: &structpb.Struct{
					Fields: expectedSubBuildProps,
				},
			}
			So(input.GetOutput(), ShouldResembleProto, expectedOutputProps)

		})

		Convey("exits after compilator build successfully ends with no swarming trigger properties", func() {
			compBuild := &buildbucket_pb.Build{
				Status:          buildbucket_pb.Status_SUCCESS,
				Id:              12345,
				SummaryMarkdown: "",
				Output: &buildbucket_pb.Build_Output{
					Properties: &structpb.Struct{},
				},
			}
			userArgs := []string{"-compilator-id", "12345", "--get-swarming-trigger-props"}
			ctx = context.WithValue(ctx, bb.FakeBBClientContextKey, compBuild)
			err := luciEXEMain(ctx, input, userArgs, sender)

			So(err, ShouldBeNil)
			So(input.Status, ShouldResemble, buildbucket_pb.Status_SUCCESS)

			expectedSubBuildProps := map[string]*structpb.Value{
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
			}
			expectedOutputProps := &buildbucket_pb.Build_Output{
				Properties: &structpb.Struct{
					Fields: expectedSubBuildProps,
				},
			}
			So(input.GetOutput(), ShouldResembleProto, expectedOutputProps)
		})

		Convey("copies correct Steps and compilator build info", func() {
			compSteps := getSteps([]string{
				"setup_build",
				"gclient config",
				"lookup GN args",
				"compile (with patch)",
				swarmingTriggerPropsStepName,
				"test_pre_run (with patch)",
				"check_network_annotations (with patch)",
				"gerrit changes",
			})
			compBuild := &buildbucket_pb.Build{
				Status:          buildbucket_pb.Status_SUCCESS,
				Id:              12345,
				SummaryMarkdown: "",
				Steps:           compSteps,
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
			ctx = context.WithValue(ctx, bb.FakeBBClientContextKey, compBuild)

			Convey("during swarmingPhase", func() {
				userArgs := []string{"-compilator-id", "12345", "--get-swarming-trigger-props"}
				err := luciEXEMain(ctx, input, userArgs, sender)

				expectedSubBuildProps := map[string]*structpb.Value{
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

				So(input.GetOutput(), ShouldResembleProto, expectedOutputProps)
				So(err, ShouldBeNil)
				So(input.Status, ShouldResemble, buildbucket_pb.Status_SUCCESS)

				expectedSteps := getSteps([]string{
					"lookup GN args",
					"compile (with patch)",
					swarmingTriggerPropsStepName,
				})
				So(input.GetSteps(), ShouldResemble, expectedSteps)
			})
			Convey("during localTestPhase", func() {
				userArgs := []string{"-compilator-id", "12345", "--get-local-tests"}
				err := luciEXEMain(ctx, input, userArgs, sender)

				expectedSubBuildProps := map[string]*structpb.Value{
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
				}
				expectedOutputProps := &buildbucket_pb.Build_Output{
					Properties: &structpb.Struct{
						Fields: expectedSubBuildProps,
					},
				}

				So(input.GetOutput(), ShouldResembleProto, expectedOutputProps)
				So(err, ShouldBeNil)
				So(input.Status, ShouldResemble, buildbucket_pb.Status_SUCCESS)

				expectedSteps := getSteps([]string{
					"test_pre_run (with patch)",
					"check_network_annotations (with patch)",
					"gerrit changes",
				})
				So(input.GetSteps(), ShouldResemble, expectedSteps)
			})
		})
	})
}
