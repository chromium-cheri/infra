// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skylab

import (
	"context"
	"infra/cmd/cros_test_platform/internal/execution/internal/common"
	"infra/cmd/cros_test_platform/internal/execution/swarming"
	"infra/libs/skylab/request"
	"infra/libs/skylab/worker"
	"math"

	build_api "go.chromium.org/chromiumos/infra/proto/go/chromite/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/config"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

type testRun struct {
	Args        request.Args
	maxAttempts int
	runnable    bool
	attempts    []*attempt
}

func newTestRun(ctx context.Context, invocation *steps.EnumerationResponse_AutotestInvocation, params *test_platform.Request_Params, workerConfig *config.Config_SkylabWorker, parentTaskID string) (*testRun, error) {
	t := testRun{runnable: true}
	a, err := requestArgs(ctx, invocation, params, workerConfig, parentTaskID)
	if err != nil {
		return nil, errors.Annotate(err, "new test run").Err()
	}
	t.Args = a
	t.maxAttempts = inferMaxAttempts(params, invocation)
	return &t, nil
}

func inferMaxAttempts(params *test_platform.Request_Params, inv *steps.EnumerationResponse_AutotestInvocation) int {
	if !params.GetRetry().GetAllow() {
		return 1
	}
	if !inv.GetTest().GetAllowRetries() {
		return 1
	}
	// # attempts = 1 + retries
	globalMax := 1 + maxIntIfZero(params.GetRetry().GetMax())
	testMax := 1 + maxIntIfZero(inv.GetTest().GetMaxRetries())
	if globalMax < testMax {
		return globalMax
	}
	return testMax
}

func maxIntIfZero(v int32) int {
	if v == 0 {
		return math.MaxInt32
	}
	return int(v)
}
func requestArgs(ctx context.Context, invocation *steps.EnumerationResponse_AutotestInvocation, params *test_platform.Request_Params, workerConfig *config.Config_SkylabWorker, parentTaskID string) (request.Args, error) {
	isClient, err := isClientTest(invocation)
	if err != nil {
		return request.Args{}, errors.Annotate(err, "create request args").Err()
	}

	provisionableDimensions, err := toProvisionableDimensions(params.SoftwareDependencies)
	if err != nil {
		return request.Args{}, errors.Annotate(err, "create request args").Err()
	}

	timeout, err := toTimeout(params)
	if err != nil {
		return request.Args{}, errors.Annotate(err, "create request args").Err()
	}

	kv := getKeyvals(params, parentTaskID)
	updateWithInvocationKeyvals(kv, invocation)
	addKeyvalsForDisplayName(ctx, kv, params, invocation)

	cmd := &worker.Command{
		TaskName:        invocation.Test.Name,
		ClientTest:      isClient,
		OutputToIsolate: true,
		TestArgs:        invocation.TestArgs,
		Keyvals:         kv,
	}
	cmd.Config(wrap(workerConfig))

	labels, err := toInventoryLabels(params, invocation.Test.Dependencies)
	if err != nil {
		return request.Args{}, errors.Annotate(err, "create request args").Err()
	}

	args := request.Args{
		Cmd:                     *cmd,
		SchedulableLabels:       *labels,
		Dimensions:              params.GetFreeformAttributes().GetSwarmingDimensions(),
		ParentTaskID:            parentTaskID,
		Priority:                params.GetScheduling().GetPriority(),
		ProvisionableDimensions: provisionableDimensions,
		SwarmingTags:            swarmingTags(cmd, workerConfig, params),
		Timeout:                 timeout,
	}

	return args, nil
}

func isClientTest(invocation *steps.EnumerationResponse_AutotestInvocation) (bool, error) {
	switch invocation.Test.ExecutionEnvironment {
	case build_api.AutotestTest_EXECUTION_ENVIRONMENT_CLIENT:
		return true, nil
	case build_api.AutotestTest_EXECUTION_ENVIRONMENT_SERVER:
		return false, nil
	default:
		return false, errors.Reason("unknown exec environment %s", invocation.Test.ExecutionEnvironment).Err()
	}
}

func addKeyvalsForDisplayName(ctx context.Context, kv map[string]string, params *test_platform.Request_Params, invocation *steps.EnumerationResponse_AutotestInvocation) {
	const displayNameKey = "label"

	if invocation.DisplayName != "" {
		kv[displayNameKey] = invocation.DisplayName
		return
	}
	kv[displayNameKey] = constructDisplayNameFromRequestParams(ctx, kv, params, invocation.GetTest().GetName())
}

const (
	suiteKey         = "suite"
	defaultSuiteName = "cros_test_platform"
)

// This is a hack to satisfy tko/parse's insistence on parsing the display name
// (aka "label") keyval to obtain semantic information about the request.
// TODO(crbug.com/1003490): Drop this once result reporting is updated to stop
// parsing the "label" keyval.
func constructDisplayNameFromRequestParams(ctx context.Context, kv map[string]string, params *test_platform.Request_Params, testName string) string {
	builds, err := common.ExtractBuilds(params.SoftwareDependencies)
	if err != nil {
		logging.Warningf(ctx,
			"Failed to get build due to error %s\n Defaulting to test name as display name: %s",
			err.Error(), testName)
		return testName
	}

	build := builds.ChromeOS
	if build == "" {
		logging.Warningf(ctx, "Build missing. Defaulting to test name as display name: %s", testName)
		return testName
	}

	suite := kv[suiteKey]
	if suite == "" {
		suite = defaultSuiteName
	}

	return build + "/" + suite + "/" + testName
}

func updateWithInvocationKeyvals(kv map[string]string, invocation *steps.EnumerationResponse_AutotestInvocation) {
	for k, v := range invocation.GetResultKeyvals() {
		if _, ok := kv[k]; !ok {
			kv[k] = v
		}
	}
}

func getKeyvals(params *test_platform.Request_Params, parentTaskID string) map[string]string {
	keyvals := params.GetDecorations().GetAutotestKeyvals()
	if keyvals == nil {
		keyvals = make(map[string]string)
	}
	if parentTaskID != "" {
		// This keyval is inspected by some downstream results consumers such as
		// goldeneye and stainless.
		// TODO(akeshet): Consider whether parameter-specified parent_job_id
		// should be respected if it was specified.
		keyvals["parent_job_id"] = parentTaskID
	}
	return keyvals
}

func swarmingTags(cmd *worker.Command, conf *config.Config_SkylabWorker, params *test_platform.Request_Params) []string {
	tags := []string{
		"luci_project:" + conf.LuciProject,
		"log_location:" + cmd.LogDogAnnotationURL,
	}
	if qa := params.GetScheduling().GetQuotaAccount(); qa != "" {
		tags = append(tags, "qs_account:"+qa)
	}
	// TODO(akeshet): Consider whether to ban qs_account, luci_project, log_location,
	// and other "special tags" from being client-specified here.
	tags = append(tags, params.GetDecorations().GetTags()...)
	return tags
}

func (t *testRun) Name() string {
	return t.Args.Cmd.TaskName
}

func (t *testRun) AttemptsRemaining() int {
	r := t.maxAttempts - len(t.attempts)
	if r > 0 {
		return r
	}
	return 0
}

func (t *testRun) AttemptedAtLeastOnce() bool {
	return len(t.attempts) > 0
}

// ValidateDependencies checks whether this test has dependencies satisfied by
// at least one Skylab bot.
func (t *testRun) ValidateDependencies(ctx context.Context, client swarming.Client) (bool, error) {
	dims, err := t.Args.StaticDimensions()
	if err != nil {
		return false, errors.Annotate(err, "validate dependencies").Err()
	}
	exists, err := client.BotExists(ctx, dims)
	if err != nil {
		return false, errors.Annotate(err, "validate dependencies").Err()
	}
	return exists, nil
}

func (t *testRun) LaunchAttempt(ctx context.Context, client swarming.Client) error {
	req, err := t.Args.SwarmingNewTaskRequest()
	if err != nil {
		return errors.Annotate(err, "launch attempt for %s", t.Name()).Err()
	}
	resp, err := client.CreateTask(ctx, req)
	if err != nil {
		return errors.Annotate(err, "launch attempt for %s", t.Name()).Err()
	}
	logging.Infof(ctx, "Launched attempt for %s as task %s", t.Name(), client.GetTaskURL(resp.TaskId))
	t.attempts = append(t.attempts, &attempt{taskID: resp.TaskId})
	return nil
}

// MarkNotRunnable marks this test run as being unable to run.
//
// In particular, this means that this test run is Completed().
func (t *testRun) MarkNotRunnable() {
	t.runnable = false
}

// Completed determines whether we have completed an attempt for this test.
func (t *testRun) Completed() bool {
	if !t.runnable {
		return true
	}
	a := t.GetLatestAttempt()
	return a != nil && a.Completed()
}

func (t *testRun) TaskResult(urler swarming.URLer) []*steps.ExecuteResponse_TaskResult {
	if !t.runnable {
		return []*steps.ExecuteResponse_TaskResult{
			{
				Name: t.Name(),
				State: &test_platform.TaskState{
					LifeCycle: test_platform.TaskState_LIFE_CYCLE_REJECTED,
					Verdict:   test_platform.TaskState_VERDICT_UNSPECIFIED,
				},
			},
		}
	}

	ret := make([]*steps.ExecuteResponse_TaskResult, len(t.attempts))
	for i, a := range t.attempts {
		ret[i] = toTaskResult(t.Name(), a, i, urler)
	}
	return ret
}

func (t *testRun) GetLatestAttempt() *attempt {
	if len(t.attempts) == 0 {
		return nil
	}
	return t.attempts[len(t.attempts)-1]
}
