// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package transform_test

import (
	"context"
	"fmt"
	"infra/cros/cmd/result_flow/internal/inventory"
	"infra/cros/cmd/result_flow/internal/transform"
	"net/http"
	"sort"
	"testing"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/analytics"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/result_flow"
	runner "go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"

	structpb "github.com/golang/protobuf/ptypes/struct"
	. "github.com/smartystreets/goconvey/convey"
	bbpb "go.chromium.org/luci/buildbucket/proto"

	libInv "infra/libs/skylab/inventory"
)

var (
	fakeTestRunUID              = "TestPlanRuns/8878535213888021808/foo"
	fakeTestRunnerBuildID int64 = 8875806983290035888
	fakeTestRunName             = "cheets_CTS_P.9.0_r12.arm-%s"
	fakeTestCaseNameBase        = "bvt/cheets_CTS_P.9.0_r12.arm.CtsAccelerationTestCases"
	fakeReadableSummary         = "some summary for %s"
	fakeModel                   = "foo-model"
	fakeTestRunnerSource        = &result_flow.Source{
		Bb: &result_flow.BuildbucketConfig{
			Host:    "cr-buildbucket.appspot.com",
			Project: "chromeos",
			Bucket:  "test_runner",
			Builder: "test_runner",
		},
	}
	fakeLogURL = "gs://chromeos-autotest-results/swarming-4d2ed35f3d799b10"
)

type fakeInvClient struct {
	model *string
}

func newFakeInventoryClient(_ *http.Client, _ string) inventory.Client {
	return &fakeInvClient{&fakeModel}
}

func (f *fakeInvClient) GetDutInfoFromHostname(ctx context.Context, h string) (*libInv.DeviceUnderTest, error) {
	return &libInv.DeviceUnderTest{
		Common: &libInv.CommonDeviceSpecs{
			Labels: &libInv.SchedulableLabels{
				Model: f.model,
			},
		},
	}, nil
}

func TestRunnerOutputToTestRun(t *testing.T) {
	cases := []struct {
		description   string
		in            *bbpb.Build
		wantTestRun   *analytics.TestRun
		wantTestCases []*analytics.TestCaseResult
	}{
		{
			"an ongoing test runner build",
			genFakeTestRunnerBuild("foo", bbpb.Status_STARTED, runner.Result_Prejob_Step_VERDICT_UNDEFINED),
			genFakeTestRun("foo", "", "RUNNING", ""),
			[]*analytics.TestCaseResult{},
		},
		{
			"test runner build failed due to prejob failure",
			genFakeTestRunnerBuild("foo", bbpb.Status_FAILURE, runner.Result_Prejob_Step_VERDICT_FAIL),
			genFakeTestRun("foo", "FAILED", "COMPLETED", "NO_VERDICT"),
			[]*analytics.TestCaseResult{},
		},
		{
			"transform a completed test runner build to analytics.[TestPlanRun|TestCaseResult]",
			genFakeTestRunnerBuild("hoo", bbpb.Status_SUCCESS, runner.Result_Prejob_Step_VERDICT_PASS,
				genFakeAutotestTestCase("foo", runner.Result_Autotest_TestCase_VERDICT_PASS),
				genFakeAutotestTestCase("hoo", runner.Result_Autotest_TestCase_VERDICT_FAIL),
			),
			genFakeTestRun("hoo", "PASSED", "COMPLETED", "FAILED"),
			[]*analytics.TestCaseResult{
				genFakeTestCaseResult("foo", "VERDICT_PASS"),
				genFakeTestCaseResult("hoo", "VERDICT_FAIL"),
			},
		},
	}
	ctx := context.Background()
	for _, c := range cases {
		Convey(c.description, t, func() {
			Convey("then CTP build is correctly converted to TestPlanRun.", func() {
				build, _ := transform.LoadTestRunnerBuildBucketResp(ctx, fakeTestRunUID, c.in, fakeTestRunnerSource.Bb, newFakeInventoryClient(nil, ""))
				got := build.ToTestRun(ctx)
				So(got, ShouldNotBeNil)
				checkTestRunEquality(got, c.wantTestRun)
				if c.wantTestCases != nil {
					cs := build.ToTestCaseResults(ctx)
					sort.Slice(cs, func(i, j int) bool { return cs[i].Uid < cs[j].Uid })
					for i := 0; i < len(cs); i++ {
						checkTestCaseEquality(cs[i], c.wantTestCases[i])
					}
				}
			})
		})
	}
}

func genFakeTestRun(label, prejobVerdict, lifeCycle, verdict string) *analytics.TestRun {
	return &analytics.TestRun{
		BuildId:      fakeTestRunnerBuildID,
		DisplayName:  fmt.Sprintf(fakeTestRunName, label),
		ExecutionUrl: genFakeTestRunnerURL(),
		ParentUid:    fakeTestRunUID,
		Timeline:     genAnalyticTimeline(),
		FullLogUrl:   fakeLogURL,
		Prejob: &analytics.TestRun_Prejob{
			Verdict: &analytics.Verdict{
				Value: prejobVerdict,
			},
		},
		Status: &analytics.Status{
			Value: lifeCycle,
		},
		Verdict: &analytics.Verdict{
			Value: verdict,
		},
	}
}

func genFakeTestRunnerURL() string {
	return fmt.Sprintf(
		"https://ci.chromium.org/p/%s/builders/%s/%s/b%d",
		fakeTestRunnerSource.Bb.GetProject(),
		fakeTestRunnerSource.Bb.GetBucket(),
		fakeTestRunnerSource.Bb.GetBuilder(),
		fakeTestRunnerBuildID,
	)
}

func genFakeTestCaseResult(label, verdict string) *analytics.TestCaseResult {
	return &analytics.TestCaseResult{
		Uid:           fmt.Sprintf("testCaseResults/%d/%s/%s", fakeTestRunnerBuildID, label, fakeTestCaseNameBase),
		DisplayName:   fmt.Sprintf("%s/%s", label, fakeTestCaseNameBase),
		ParentBuildId: fakeTestRunnerBuildID,
		Verdict: &analytics.Verdict{
			Value: verdict,
		},
		HumanReadableSummary: fmt.Sprintf(fakeReadableSummary, label),
	}
}

func genFakeTestRunnerBuild(label string, status bbpb.Status, prejobVerdict runner.Result_Prejob_Step_Verdict, cs ...*runner.Result_Autotest_TestCase) *bbpb.Build {
	res := &bbpb.Build{
		Id:         fakeTestRunnerBuildID,
		CreateTime: fakeCreateTime,
		StartTime:  fakeStartTime,
		EndTime:    fakeEndTime,
		Status:     status,
		Input: testRunnerRequestsToInputField(
			genFakeTestRunnerRequest(label),
		),
	}
	if int(status)&int(bbpb.Status_ENDED_MASK) != 0 {
		res.Output = pbToOutputField(
			genFakeTestRunnerResult(prejobVerdict, cs...),
			"compressed_result",
		)
	}
	return res
}

func testRunnerRequestsToInputField(request *runner.Request) *bbpb.Build_Input {
	m, _ := marshalPB(request)
	return &bbpb.Build_Input{
		Properties: &structpb.Struct{
			Fields: map[string]*structpb.Value{
				"request": m,
			},
		},
	}
}

func genFakeTestRunnerRequest(label string) *runner.Request {
	return &runner.Request{
		Test: &runner.Request_Test{
			Harness: &runner.Request_Test_Autotest_{
				Autotest: &runner.Request_Test_Autotest{
					DisplayName: fmt.Sprintf(fakeTestRunName, label),
				},
			},
		},
	}
}

func genFakeTestRunnerResult(prejobVerdict runner.Result_Prejob_Step_Verdict, cs ...*runner.Result_Autotest_TestCase) *runner.Result {
	return &runner.Result{
		Prejob: &runner.Result_Prejob{
			Step: []*runner.Result_Prejob_Step{
				{
					Verdict: prejobVerdict,
				},
			},
		},
		Harness: &runner.Result_AutotestResult{
			AutotestResult: &runner.Result_Autotest{
				TestCases: cs,
			},
		},
	}
}

func genFakeAutotestTestCase(label string, verdict runner.Result_Autotest_TestCase_Verdict) *runner.Result_Autotest_TestCase {
	return &runner.Result_Autotest_TestCase{
		Name:                 fmt.Sprintf("%s/%s", label, fakeTestCaseNameBase),
		HumanReadableSummary: fmt.Sprintf(fakeReadableSummary, label),
		Verdict:              verdict,
	}
}

func checkTestRunEquality(want, got *analytics.TestRun) {
	So(got.BuildId, ShouldEqual, want.BuildId)
	So(got.DisplayName, ShouldEqual, want.DisplayName)
	So(got.ExecutionUrl, ShouldEqual, want.ExecutionUrl)
	So(got.ParentUid, ShouldEqual, want.ParentUid)
	So(got.Model, ShouldEqual, want.Model)
	So(got.GetVerdict().GetValue(), ShouldEqual, want.GetVerdict().GetValue())
	So(got.GetStatus().GetValue(), ShouldResemble, want.GetStatus().GetValue())
	So(got.Timeline, ShouldResemble, want.Timeline)
}

func checkTestCaseEquality(want, got *analytics.TestCaseResult) {
	So(got.Uid, ShouldEqual, want.Uid)
	So(got.DisplayName, ShouldEqual, want.DisplayName)
	So(got.ParentBuildId, ShouldEqual, want.ParentBuildId)
	So(got.GetVerdict().GetValue(), ShouldEqual, want.GetVerdict().GetValue())
	So(got.HumanReadableSummary, ShouldEqual, want.HumanReadableSummary)
}
