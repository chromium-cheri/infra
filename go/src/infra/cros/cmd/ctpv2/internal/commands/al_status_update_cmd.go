// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"
	"strconv"

	ctppb "go.chromium.org/chromiumos/infra/proto/go/test_platform/v2"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/common_lib/tools/outputprops"
	"infra/cros/cmd/ctpv2/data"
)

// AlStatusUpdateCmd represents al state update cmd.
type AlStatusUpdateCmd struct {
	*interfaces.AbstractSingleCmdByNoExecutor

	// Deps
	AlStateInfo *data.AlStateInfo

	AllTestResults map[string]*data.TestResults
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *AlStatusUpdateCmd) ExtractDependencies(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.PrePostFilterStateKeeper:
		err = cmd.extractDepsFromPrePostStateKeeper(ctx, sk)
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
func (cmd *AlStatusUpdateCmd) UpdateStateKeeper(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	return nil
}

func (cmd *AlStatusUpdateCmd) extractDepsFromFilterStateKeeper(
	ctx context.Context,
	sk *data.FilterStateKeeper) error {

	if sk.AlStateInfo == nil {
		logging.Warningf(ctx, "cmd %q missing optional dependency: AlStateInfo", cmd.GetCommandType())
	}

	cmd.AlStateInfo = sk.AlStateInfo
	cmd.AllTestResults = sk.SuiteTestResults

	return nil
}

func (cmd *AlStatusUpdateCmd) extractDepsFromPrePostStateKeeper(
	ctx context.Context,
	sk *data.PrePostFilterStateKeeper) error {

	if sk.AlStateInfo == nil {
		logging.Warningf(ctx, "cmd %q missing optional dependency: AlStateInfo", cmd.GetCommandType())
	}

	cmd.AlStateInfo = sk.AlStateInfo

	return nil
}

// SummaryItem is used in the tracking map to aggregate results for test run
// totals.
type SummaryItem struct {
	totalTestCount          int
	totalFailedTestCount    int
	totalFailedTestRunCount int
}

// Execute executes the command.
func (cmd *AlStatusUpdateCmd) Execute(ctx context.Context) error {
	var err error
	// Skip the step completely for now if the event state is nil
	// TODO (azrahman:atp): undo this once output props support is added here
	if cmd.AlStateInfo == nil || cmd.AlStateInfo.CurrentTestJobEvent == nil {
		return nil
	}

	currTestJobEvent := cmd.AlStateInfo.CurrentTestJobEvent

	step, ctx := build.StartStep(ctx, "Al Status Update")
	defer func() { step.End(err) }()

	common.WriteAnyObjectToStepLog(ctx, step, currTestJobEvent, "current test job event state")
	id, err := common.PublishToTestJobEventPubSub(ctx, cmd.AlStateInfo.TestJobEventPubSubClient, currTestJobEvent)
	if err != nil {
		common.WriteStringToStepLog(ctx, step, fmt.Sprintf("err while publishing with id %s: %s", id, err.Error()), "pubsub publish error")
		err = nil
	}

	// If there are results in the map (after the schedule tests step) then
	// write the result totals to the output props.
	if cmd.AllTestResults != nil {
		// Collect the results from the each the the test results
		summaryTotals := map[string]*SummaryItem{}

		for _, testResult := range cmd.AllTestResults {
			// TODO(juahurta): Only track the last attempt. In the future we do want
			// to count the results if the test was retried.
			key := testResult.Suite
			if _, ok := summaryTotals[key]; !ok {
				summaryTotals[key] = &SummaryItem{
					totalTestCount:          0,
					totalFailedTestCount:    0,
					totalFailedTestRunCount: 0,
				}
			}

			// Get and add the totals to the tracking map.
			totalTestCount, totalFailedTestCount, totalFailedTestRunCount := testResult.GetTestCounts()
			summaryTotals[key].totalTestCount += totalTestCount
			summaryTotals[key].totalFailedTestCount += totalFailedTestCount
			summaryTotals[key].totalFailedTestRunCount += totalFailedTestRunCount
		}

		// Write the aggregates to a map that will then be written to the output
		// properties of the build.
		outputPropsMap := &ctppb.SummaryMap{
			Summaries: map[string]*ctppb.Items{},
		}
		for key, item := range summaryTotals {
			// Add the pass/fail counts to the summary as key:value pairs.
			totalTestCountItem := &ctppb.Item{
				Key:   "totalTestCount",
				Value: strconv.FormatInt(int64(item.totalTestCount), 10),
			}
			totalFailedTestCountItem := &ctppb.Item{
				Key:   "totalFailedTestCount",
				Value: strconv.FormatInt(int64(item.totalFailedTestCount), 10),
			}
			totalFailedTestRunCountItem := &ctppb.Item{
				Key:   "totalFailedTestRunCount",
				Value: strconv.FormatInt(int64(item.totalFailedTestRunCount), 10),
			}
			outputPropsMap.Summaries[key] = &ctppb.Items{
				Items: []*ctppb.Item{
					totalTestCountItem,
					totalFailedTestCountItem,
					totalFailedTestRunCountItem,
				},
			}
		}

		// Write the pass/fail summary map to the sub-build's output properties.
		outputprops.CTPv2PassFail.SetOutput(ctx, outputPropsMap)
	}

	return err
}

// NewAlStatusUpdateCmd returns a new AlStatusUpdateCmd
func NewAlStatusUpdateCmd() *AlStatusUpdateCmd {
	abstractCmd := interfaces.NewAbstractCmd(AlStatusUpdateCmdType)
	abstractSingleCmdByNoExecutor := &interfaces.AbstractSingleCmdByNoExecutor{AbstractCmd: abstractCmd}
	return &AlStatusUpdateCmd{AbstractSingleCmdByNoExecutor: abstractSingleCmdByNoExecutor}
}
