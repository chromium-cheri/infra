// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package transform

import (
	"context"
	"fmt"
	"infra/cros/cmd/result_flow/internal/inventory"
	"regexp"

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
	botID      string

	req *runner.Request
	res *runner.Result

	invC inventory.Client
}

// LoadTestRunnerBuildBucketResp loads a Test Runner build from Buildbucket response.
func LoadTestRunnerBuildBucketResp(ctx context.Context, parentUID string, b *bbpb.Build, bb *result_flow.BuildbucketConfig, invC inventory.Client) (TestRunResult, error) {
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
		invC:       invC,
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
	v, ok := getOutputPropertiesValue(b, "compressed_result")
	if !ok {
		logging.Infof(ctx, "Build has no output properties yet, %d", b.GetId())
		return c, nil
	}
	botID, ok := getOutputPropertiesValue(b, "bot_id")
	if !ok {
		logging.Infof(ctx, "Build has no bot ID attached, %d", b.GetId())
	}
	c.botID = botID.GetStringValue()
	setDefaultStructValues(b.GetOutput().GetProperties())
	c.res, err = extractTestRunnerResult(v)
	return c, err
}

func structPBToTestRunnerRequest(from *structpb.Value) (*runner.Request, error) {
	res, err := unmarshalStructPB(from, &runner.Request{})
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
		pb, err := unmarshalCompressedString(b64, &runner.Result{})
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
func (c *testRunner) ToTestRun(ctx context.Context) *analytics.TestRun {
	var err error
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
		Status: inferTestRunStatus(c.status),
	}
	if c.res != nil {
		r.Verdict = inferTestRunVerdict(c.status, c.res)
		r.FullLogUrl = c.res.GetAutotestResult().GetSynchronousLogDataUrl()
		r.Prejob = inferPrejobVerdict(c.res)
		if r.Model, err = fetchModelName(ctx, c.invC, c.botID); err != nil {
			logging.Errorf(ctx, "Failed to fetch model name, err: %v", err)
		}
	}
	return r
}

func inferTestRunStatus(s bbpb.Status) *analytics.Status {
	// Map the test runner build status to the status of a TestRun.
	// As long as the build has reached its end, in spite of its result,
	// the TestRun is considered "COMPLETED".
	m := map[bbpb.Status]string{
		bbpb.Status_STATUS_UNSPECIFIED: "UNSPECIFIED",
		bbpb.Status_SCHEDULED:          "PENDING",
		bbpb.Status_STARTED:            "RUNNING",
		bbpb.Status_SUCCESS:            "COMPLETED",
		bbpb.Status_FAILURE:            "COMPLETED",
		bbpb.Status_INFRA_FAILURE:      "COMPLETED",
		bbpb.Status_CANCELED:           "CANCELLED",
	}
	return &analytics.Status{
		Value: m[s],
	}
}

func inferTestRunVerdict(status bbpb.Status, res *runner.Result) *analytics.Verdict {
	verdict := "UNSPECIFIED"
	if int(status)&int(bbpb.Status_ENDED_MASK) != 0 {
		verdict = "NO_VERDICT"
	}
	// Only mark the TestRun "PASSED" if all its test cases passed. If no test cases
	// attached in the result, keep "NO_VERDICT".
	if len(res.GetAutotestResult().GetTestCases()) > 0 {
		verdict = "PASSED"
		for _, v := range res.GetAutotestResult().GetTestCases() {
			if v.GetVerdict() != runner.Result_Autotest_TestCase_VERDICT_PASS {
				verdict = "FAILED"
				break
			}
		}
	}
	return &analytics.Verdict{
		Value: verdict,
	}
}

func inferPrejobVerdict(res *runner.Result) *analytics.TestRun_Prejob {
	m := map[runner.Result_Prejob_Step_Verdict]string{
		runner.Result_Prejob_Step_VERDICT_UNDEFINED: "UNSPECIFIED",
		runner.Result_Prejob_Step_VERDICT_PASS:      "PASSED",
		runner.Result_Prejob_Step_VERDICT_FAIL:      "FAILED",
	}
	verdict := "UNSPECIFIED"
	if len(res.GetPrejob().GetStep()) > 0 {
		verdict = m[res.GetPrejob().GetStep()[0].GetVerdict()]
	}
	return &analytics.TestRun_Prejob{
		Verdict: &analytics.Verdict{
			Value: verdict,
		},
	}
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
			ParentBuildId: c.id,
			Verdict: &analytics.Verdict{
				Value: v.GetVerdict().String(),
			},
			HumanReadableSummary: v.GetHumanReadableSummary(),
		})
	}
	return r
}

func fetchModelName(ctx context.Context, c inventory.Client, bot string) (string, error) {
	dutHostName, err := botIDToDutHostName(bot)
	if err != nil {
		return "", err
	}
	dut, err := c.GetDutInfoFromHostname(ctx, dutHostName)
	if err != nil {
		return "", err
	}
	return dut.GetCommon().GetLabels().GetModel(), nil
}

func botIDToDutHostName(bot string) (string, error) {
	re := regexp.MustCompile("crossk-([a-z,0-9,-]*)")
	match := re.FindStringSubmatch(bot)
	if len(match) != 2 {
		return "", fmt.Errorf("failed to extract DUT name from %s", bot)
	}
	return match[1], nil
}
