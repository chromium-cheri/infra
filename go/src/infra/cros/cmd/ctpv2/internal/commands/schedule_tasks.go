// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/ctpv2/data"
	"strings"
	"sync"
	"time"

	"go.chromium.org/chromiumos/config/go/test/api"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
)

const (
	TestStepNameTemplate = "request %s-%s.hw.%s"
)

// ScheduleTasksCmd represents test execution cmd.
type ScheduleTasksCmd struct {
	*interfaces.AbstractSingleCmdByNoExecutor

	// Deps
	MiddledOutResp *data.MiddleOutResponse
	BuildState     *build.State
	Scheduler      interfaces.SchedulerInterface

	// Updates
	// Should include CTP output props? (Discuss)
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *ScheduleTasksCmd) ExtractDependencies(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.FilterStateKeeper:
		err = cmd.extractDepsFromFilterStateKeeper(ctx, sk)

	default:
		return fmt.Errorf("StateKeeper '%T' is not supported by cmd type %s.", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Annotate(err, "error during extracting dependencies for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

// UpdateStateKeeper updates the state keeper with info from the cmd.
func (cmd *ScheduleTasksCmd) UpdateStateKeeper(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.FilterStateKeeper:
		err = cmd.updateFilterStateKeeper(ctx, sk)
	}

	if err != nil {
		return errors.Annotate(err, "error during updating for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

func (cmd *ScheduleTasksCmd) extractDepsFromFilterStateKeeper(
	ctx context.Context,
	sk *data.FilterStateKeeper) error {

	if sk.MiddledOutResp != nil {
		cmd.MiddledOutResp = sk.MiddledOutResp
	}

	if sk.BuildState != nil {
		cmd.BuildState = sk.BuildState
	}

	if sk.Scheduler != nil {
		cmd.Scheduler = sk.Scheduler
	}

	return nil
}

func (cmd *ScheduleTasksCmd) updateFilterStateKeeper(ctx context.Context, sk *data.FilterStateKeeper) error {
	// Set CTP output props

	return nil
}

// Execute executes the command.
func (cmd *ScheduleTasksCmd) Execute(ctx context.Context) error {
	var err error
	step, ctx := build.StartStep(ctx, "Schedule tasks")
	defer func() { step.End(err) }()

	return cmd.Execute2(ctx)
}

func (cmd *ScheduleTasksCmd) Execute2(ctx context.Context) error {
	var err error
	step, ctx := build.StartStep(ctx, "Schedule tasks_2")
	defer func() { step.End(err) }()

	wg := &sync.WaitGroup{}
	for _, trReq := range cmd.MiddledOutResp.TrReqs {
		wg.Add(1)
		logging.Infof(ctx, "scheduling task...")
		go CreateBBReq(ctx, trReq, cmd.BuildState, cmd.MiddledOutResp.SuiteInfo, wg, cmd.Scheduler)
	}
	wg.Wait()

	return nil

}

func CreateBBReq(ctx context.Context, trReq *data.TrRequest, buildState *build.State, suiteInfo *api.SuiteInfo, wg *sync.WaitGroup, scheduler interfaces.SchedulerInterface) (*buildbucketpb.ScheduleBuildRequest, error) {
	defer wg.Done()
	hwDef := trReq.Req.GetHwDefinition()[0]
	testCases := trReq.Tcs
	board := strings.ToLower(hwDef.GetDutInfo().GetChromeos().GetDutModel().GetBuildTarget())
	//model := strings.ToLower(hwDef.GetDutInfo().GetChromeos().GetDutModel().GetModelName())
	suiteName := suiteInfo.GetSuiteRequest().GetTestSuite().GetName()
	//boardModelVariant := fmt.Sprintf("%s-%s", board, model)

	var err error
	step, ctx := build.StartStep(ctx, fmt.Sprintf(TestStepNameTemplate, board, "release", suiteName))
	defer func() { step.End(err) }()

	if len(trReq.Req.GetHwDefinition()) == 0 {
		return nil, nil
	}
	if len(trReq.Tcs) == 0 {
		return nil, nil
	}

	builderId := &buildbucketpb.BuilderID{
		Project: "chromeos",
		Bucket:  "test_runner",
		Builder: "test_runner",
	}

	// req1, err := args.NewBBRequest(builderId)
	// if err != nil {
	// 	return err
	// }

	bbClient, err := newBBClient(ctx)
	if err != nil {
		return nil, nil
	}

	// resp, err := bbClient.ScheduleBuild(ctx, req1)
	// if err != nil {
	// 	return err
	// }

	// Create a bbTask
	bbTask := data.BBTask{BBClient: &bbClient, BuilderId: builderId, CanOutliveParent: true}
	// err = bbTask.ScheduleBuild(ctx, hwDef, testCases, buildState, suiteInfo)
	// if err != nil {
	// 	logging.Infof(ctx, "error while scheduling build: %s", err)
	// } else {
	// 	step.SetSummaryMarkdown(fmt.Sprintf("[latest attempt](%s)", BBUrl(builderId, bbTask.ScheduledBuild.Id)))
	// }

	// Generate req
	req, err := bbTask.GenerateReq(ctx, hwDef, testCases, buildState, suiteInfo)
	if err != nil {
		logging.Infof(ctx, "error while generating req: %s", err)
		return nil, errors.Annotate(err, "error while generating req:").Err()
	} else {
		if scheduler != nil {
			return nil, fmt.Errorf("empty scheduler")
		}
		err = scheduler.Setup(ctx)
		if err != nil {
			logging.Infof(ctx, "error while setting up scheduler: %s", err)
			return nil, errors.Annotate(err, "error while setting up scheduler").Err()
		}
		scheduledBuild, err := scheduler.ScheduleRequest(ctx, req)
		if err != nil {
			logging.Infof(ctx, "error while scheduling req: %s", err)
			return nil, errors.Annotate(err, "error while generating req:").Err()
		}
		step.SetSummaryMarkdown(fmt.Sprintf("[latest attempt](%s)", BBUrl(builderId, scheduledBuild.Id)))
	}

	// Spit out the request
	requestData, err := json.MarshalIndent(bbTask.BuildRequest, "", "  ")
	if err != nil {
		logging.Infof(
			ctx,
			"error during writing request data to log: %s",
			err.Error())
	}
	step.Log("BB Request").Write(requestData)

	// Monitor here
	loopSleepInterval := 30 * time.Second

	if bbTask.ScheduledBuild != nil {
		statusReq := &buildbucketpb.GetBuildStatusRequest{
			Id: bbTask.ScheduledBuild.Id,
		}
		for {
			// Check Build status.
			b, err := bbClient.GetBuildStatus(ctx, statusReq)
			if err != nil {
				logging.Infof(ctx, "error while getting build status: %s", err)
			}

			if int(b.GetStatus())&int(buildbucketpb.Status_ENDED_MASK) != 0 {
				if b.GetStatus() != buildbucketpb.Status_SUCCESS {
					err = fmt.Errorf("test_runner failed")
				}
				break
			}

			select {
			case <-ctx.Done():
				// A timeout while waiting for tests to complete is reported as
				// aborts when summarizing individual tests' results.
				// The execute step completes without errors.
				return nil, nil
			case <-clock.After(ctx, loopSleepInterval):
			}
		}
	}

	return nil, nil
}

// URL is the Buildbucket URL of the task.
func BBUrl(builderId *buildbucketpb.BuilderID, bbId int64) string {
	return fmt.Sprintf("https://ci.chromium.org/p/%s/builders/%s/%s/b%d", builderId.Project, builderId.Bucket, builderId.Builder, bbId)
}

func NewScheduleTasksCmd() *ScheduleTasksCmd {
	abstractCmd := interfaces.NewAbstractCmd(ScheduleTasksCmdType)
	abstractSingleCmdByNoExecutor := &interfaces.AbstractSingleCmdByNoExecutor{AbstractCmd: abstractCmd}
	return &ScheduleTasksCmd{AbstractSingleCmdByNoExecutor: abstractSingleCmdByNoExecutor}
}
