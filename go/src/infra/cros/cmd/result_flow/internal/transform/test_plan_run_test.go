// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package transform

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/base64"
	"fmt"
	"sort"
	"testing"

	"go.chromium.org/chromiumos/infra/proto/go/chromiumos"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/analytics"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/result_flow"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"

	"google.golang.org/protobuf/types/known/structpb"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes/timestamp"
	. "github.com/smartystreets/goconvey/convey"
	pb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
)

var (
	fakeBuildID    int64 = 8878535213888021808
	fakeCreateTime       = &timestamp.Timestamp{Seconds: 1600000000}
	fakeStartTime        = &timestamp.Timestamp{Seconds: 1600000000 + 3600}
	fakeEndTime          = &timestamp.Timestamp{Seconds: 1600000000 + 3600*2}
	fakeSource           = &result_flow.Source{
		Bb: &result_flow.BuildbucketConfig{
			Host:    "cr-buildbucket.appspot.com",
			Project: "chromeos",
			Bucket:  "testplatform",
			Builder: "cros_test_platform",
		},
	}
)

func TestBuildToTestPlanRuns(t *testing.T) {
	cases := []struct {
		description string
		in          *pb.Build
		out         []*analytics.TestPlanRun
	}{
		{
			"Transform an ongoing CTP build to analytics.TestPlanRun",
			genFakeBuild(
				requestToInputField(
					map[string]*test_platform.Request{
						"foo": genFakeTestPlatformRequest("foo"),
					},
				),
				nil,
			),
			[]*analytics.TestPlanRun{
				{
					Uid:           "TestPlanRuns/8878535213888021808/foo",
					Suite:         "foo-suite",
					ExecutionUrl:  "https://ci.chromium.org/p/chromeos/builders/testplatform/cros_test_platform/b8878535213888021808",
					DutPool:       "foo-pool",
					BuildTarget:   "foo",
					ChromeosBuild: "foo-release/R83-13020.67.0",
					Status:        nil,
					Timeline:      genAnalyticTimeline(),
				},
			},
		},
		{
			"Transform a completed CTP build to analytics.TestPlanRun",
			genFakeBuild(
				requestToInputField(
					map[string]*test_platform.Request{
						"hoo": genFakeTestPlatformRequest("hoo"),
					},
				),
				responseToOutputField(
					genFakeTestPlatformResponses(
						"hoo",
						test_platform.TaskState_LIFE_CYCLE_COMPLETED,
					),
				),
			),
			[]*analytics.TestPlanRun{
				{
					Uid:           "TestPlanRuns/8878535213888021808/hoo",
					Suite:         "hoo-suite",
					ExecutionUrl:  "https://ci.chromium.org/p/chromeos/builders/testplatform/cros_test_platform/b8878535213888021808",
					DutPool:       "hoo-pool",
					BuildTarget:   "hoo",
					ChromeosBuild: "hoo-release/R83-13020.67.0",
					Status: &analytics.Status{
						Value: "LIFE_CYCLE_COMPLETED",
					},
					Timeline: genAnalyticTimeline(),
				},
			},
		},
	}
	ctx := context.Background()
	for _, c := range cases {
		Convey(c.description, t, func() {
			Convey("then CTP build is correctly converted to TestPlanRun.", func() {
				build, _ := LoadRawBuildBucketResp(ctx, c.in, fakeSource.Bb)
				results := build.ToTestPlanRuns(ctx)
				sort.Slice(results, func(i, j int) bool { return results[i].Uid < results[j].Uid })
				So(results, ShouldNotBeNil)
				for i := 0; i < len(results); i++ {
					So(results[i].Uid, ShouldEqual, c.out[i].Uid)
					So(results[i].Suite, ShouldEqual, c.out[i].Suite)
					So(results[i].ExecutionUrl, ShouldEqual, c.out[i].ExecutionUrl)
					So(results[i].DutPool, ShouldEqual, c.out[i].DutPool)
					So(results[i].BuildTarget, ShouldEqual, c.out[i].BuildTarget)
					So(results[i].ChromeosBuild, ShouldEqual, c.out[i].ChromeosBuild)
					So(results[i].Status, ShouldResemble, c.out[i].Status)
					So(results[i].Timeline, ShouldResemble, c.out[i].Timeline)
				}

			})
		})
	}
}

func genFakeBuild(input *pb.Build_Input, output *pb.Build_Output) *pb.Build {
	res := &pb.Build{
		Id:         fakeBuildID,
		CreateTime: fakeCreateTime,
		StartTime:  fakeStartTime,
		EndTime:    fakeEndTime,
		Input:      input,
	}
	if output != nil {
		res.Output = output
	}
	return res
}

func genAnalyticTimeline() *analytics.Timeline {
	return &analytics.Timeline{
		CreateTime: fakeCreateTime,
		StartTime:  fakeStartTime,
		EndTime:    fakeEndTime,
	}
}

func genFakePool(b string) string {
	return b + "-pool"
}

func genFakeCrOSBuild(b string) string {
	return fmt.Sprintf("%s-release/R83-13020.67.0", b)
}

func genFakeSuite(b string) string {
	return b + "-suite"
}

func genFakeTestPlatformRequest(board string) *test_platform.Request {
	return &test_platform.Request{
		Params: &test_platform.Request_Params{
			SoftwareAttributes: &test_platform.Request_Params_SoftwareAttributes{
				BuildTarget: &chromiumos.BuildTarget{
					Name: board,
				},
			},
			Scheduling: &test_platform.Request_Params_Scheduling{
				Pool: &test_platform.Request_Params_Scheduling_UnmanagedPool{
					UnmanagedPool: genFakePool(board),
				},
			},
			SoftwareDependencies: []*test_platform.Request_Params_SoftwareDependency{
				{
					Dep: &test_platform.Request_Params_SoftwareDependency_ChromeosBuild{
						ChromeosBuild: genFakeCrOSBuild(board),
					},
				},
			},
		},
		TestPlan: &test_platform.Request_TestPlan{

			Suite: []*test_platform.Request_Suite{
				{
					Name: genFakeSuite(board),
				},
			},
		},
	}
}

func requestToInputField(requests map[string]*test_platform.Request) *pb.Build_Input {
	rs, _ := requestsToStructPB(requests)
	return &pb.Build_Input{
		Properties: &structpb.Struct{
			Fields: map[string]*structpb.Value{
				"requests": rs,
			},
		},
	}
}

func requestToStructPB(from *test_platform.Request) (*structpb.Value, error) {
	m := jsonpb.Marshaler{}
	jsonStr, err := m.MarshalToString(from)
	if err != nil {
		return nil, err
	}
	reqStruct := &structpb.Struct{}
	if err := jsonpb.UnmarshalString(jsonStr, reqStruct); err != nil {
		return nil, err
	}
	return &structpb.Value{
		Kind: &structpb.Value_StructValue{StructValue: reqStruct},
	}, nil
}

func requestsToStructPB(from map[string]*test_platform.Request) (*structpb.Value, error) {
	fs := make(map[string]*structpb.Value)
	for k, r := range from {
		v, err := requestToStructPB(r)
		if err != nil {
			return nil, errors.Annotate(err, "requests to struct pb (%s)", k).Err()
		}
		fs[k] = v
	}
	return &structpb.Value{
		Kind: &structpb.Value_StructValue{
			StructValue: &structpb.Struct{
				Fields: fs,
			},
		},
	}, nil
}

func genFakeTestPlatformResponses(key string, lifeCycle test_platform.TaskState_LifeCycle) *steps.ExecuteResponses {
	return &steps.ExecuteResponses{
		TaggedResponses: map[string]*steps.ExecuteResponse{
			key: {
				State: &test_platform.TaskState{
					LifeCycle: lifeCycle,
				},
			},
		},
	}
}

func responseToOutputField(responses *steps.ExecuteResponses) *pb.Build_Output {
	return &pb.Build_Output{
		Properties: &structpb.Struct{
			Fields: map[string]*structpb.Value{
				"compressed_responses": {
					Kind: &structpb.Value_StringValue{
						StringValue: compress(responses),
					},
				},
			},
		},
	}
}

func compress(responses *steps.ExecuteResponses) string {
	wire, _ := proto.Marshal(responses)
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	w.Write(wire)
	w.Close()
	return base64.StdEncoding.EncodeToString(b.Bytes())
}
