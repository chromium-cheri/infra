// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package transform

import (
	"context"
	"fmt"

	structpb "github.com/golang/protobuf/ptypes/struct"
	"github.com/golang/protobuf/ptypes/timestamp"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/analytics"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/result_flow"
	runner "go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	bbpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

// TestRunResult presents a test run and test cases it executed.
type TestRunResult interface {
	ToTestRun(context.Context) *analytics.TestRun
	ToTestCaseResults(context.Context) []*analytics.TestCaseResult
}

type testRunner struct {
	bb         *result_flow.BuildbucketConfig
	id         int64
	parentID   string
	status     bbpb.Status
	createTime *timestamp.Timestamp
	startTime  *timestamp.Timestamp
	endTime    *timestamp.Timestamp

	req *runner.Request
	res *runner.Result
}

// LoadTestRunnerBuildBucketResp loads a Test Runner build from Buildbucket response.
func LoadTestRunnerBuildBucketResp(ctx context.Context, parentUID string, b *bbpb.Build, bb *result_flow.BuildbucketConfig) (TestRunResult, error) {
	if b == nil {
		return nil, fmt.Errorf("empty build")
	}
	c := &testRunner{
		bb:         bb,
		id:         b.GetId(),
		parentID:   parentUID,
		status:     b.GetStatus(),
		createTime: b.GetCreateTime(),
		startTime:  b.GetStartTime(),
		endTime:    b.GetEndTime(),
	}
	var err error
	prop := b.GetInput().GetProperties()
	if prop == nil {
		return nil, fmt.Errorf("Build has no input properties found, %d", b.GetId())
	}
	setDefaultStructValues(prop)
	op := prop.GetFields()
	if rValue, ok := op["request"]; ok {
		if c.req, err = structPBToTestRunnerRequest(rValue); err != nil {
			return nil, errors.Annotate(err, "failed to extract CTP request").Err()
		}
	}
	v, ok := getStructPBValue(b, "compressed_result")
	if !ok {
		logging.Infof(ctx, "Build has no output properties yet, %d", b.GetId())
		return c, nil
	}
	setDefaultStructValues(b.GetOutput().GetProperties())
	c.res, err = extractTestRunnerResult(v)
	return c, err
}

func structPBToTestRunnerRequest(from *structpb.Value) (*runner.Request, error) {
	res, err := structPBToPB(from, &runner.Request{})
	if err != nil {
		return nil, errors.Annotate(err, "struct PB to TestRunner request").Err()
	}
	request, ok := res.(*runner.Request)
	if !ok {
		return nil, errors.Annotate(err, "struct PB to TestRunner request").Err()
	}
	return request, nil
}

func extractTestRunnerResult(rs *structpb.Value) (*runner.Result, error) {
	if b64 := rs.GetStringValue(); b64 != "" {
		pb, err := compressedStructPBToPB(b64, &runner.Result{})
		if err != nil {
			return nil, errors.Annotate(err, "extract TestRunner Build Data").Err()
		}
		result, ok := pb.(*runner.Result)
		if !ok {
			return nil, errors.Annotate(err, "extract TestRunner Build Data").Err()
		}
		return result, nil
	}
	return nil, fmt.Errorf("Failed to find result field")
}

// ToTestRun derives a TestRun entity from a test runner build.
// TODO: figure out how to get Model from test runner.
func (c *testRunner) ToTestRun(context.Context) *analytics.TestRun {
	r := &analytics.TestRun{
		BuildId:      c.id,
		DisplayName:  c.req.GetTest().GetAutotest().GetDisplayName(),
		ExecutionUrl: inferExecutionURL(c.bb, c.id),
		ParentUid:    c.parentID,
		Timeline: &analytics.Timeline{
			CreateTime: c.createTime,
			StartTime:  c.startTime,
			EndTime:    c.endTime,
		},
		Status: &analytics.Status{
			Value: c.status.String(),
		},
	}
	if c.res != nil {
		r.Verdict = &analytics.Verdict{
			Value: inferTestRunVerdict(c.res),
		}
		r.FullLogUrl = c.res.GetAutotestResult().GetSynchronousLogDataUrl()
		r.Prejob = &analytics.TestRun_Prejob{
			Verdict: &analytics.Verdict{
				Value: inferPrejobVerdict(c.res),
			},
		}
	}
	return r
}

func inferTestRunVerdict(res *runner.Result) string {
	if len(res.GetAutotestResult().GetTestCases()) > 0 {
		for _, v := range res.GetAutotestResult().GetTestCases() {
			if v.GetVerdict() != runner.Result_Autotest_TestCase_VERDICT_PASS {
				return runner.Result_Autotest_TestCase_VERDICT_FAIL.String()
			}
		}
		return runner.Result_Autotest_TestCase_VERDICT_PASS.String()
	}

	return runner.Result_Autotest_TestCase_VERDICT_UNDEFINED.String()
}

func inferPrejobVerdict(res *runner.Result) string {
	if len(res.GetPrejob().GetStep()) > 0 {
		return res.GetPrejob().GetStep()[0].GetVerdict().String()
	}
	return runner.Result_Prejob_Step_VERDICT_UNDEFINED.String()
}

func (c *testRunner) ToTestCaseResults(context.Context) []*analytics.TestCaseResult {
	if c.res == nil {
		return nil
	}
	var r []*analytics.TestCaseResult
	for _, v := range c.res.GetAutotestResult().GetTestCases() {
		r = append(r, &analytics.TestCaseResult{
			Uid:           fmt.Sprintf("testCaseResults/%d/%s", c.id, v.GetName()),
			DisplayName:   v.GetName(),
			ParentBuildId: fmt.Sprintf("%d", c.id),
			Verdict: &analytics.Verdict{
				Value: v.GetVerdict().String(),
			},
			HumanReadableSummary: v.GetHumanReadableSummary(),
		})
	}
	return r
}
