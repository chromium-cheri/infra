// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/luciexe/build"

	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/ctpv2/data"
)

// SummarizeCmd represents summarizing of all test results cmd.
type SummarizeCmd struct {
	*interfaces.AbstractSingleCmdByNoExecutor

	// Deps
	AllTestResults map[string][]*data.TestResults
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *SummarizeCmd) ExtractDependencies(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.PrePostFilterStateKeeper:
		err = cmd.extractDepsFromFilterStateKeepr(ctx, sk)

	default:
		return fmt.Errorf("StateKeeper '%T' is not supported by cmd type %s.", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Annotate(err, "error during extracting dependencies for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

// UpdateStateKeeper updates the state keeper with info from the cmd.
func (cmd *SummarizeCmd) UpdateStateKeeper(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.PrePostFilterStateKeeper:
		err = cmd.updateLocalTestStateKeeper(ctx, sk)
	}

	if err != nil {
		return errors.Annotate(err, "error during updating for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

func (cmd *SummarizeCmd) extractDepsFromFilterStateKeepr(
	ctx context.Context,
	sk *data.PrePostFilterStateKeeper) error {

	if sk.AllTestResults == nil || len(sk.AllTestResults) == 0 {
		return fmt.Errorf("Cmd %q missing dependency: AllTestResults", cmd.GetCommandType())
	}

	cmd.AllTestResults = sk.AllTestResults

	return nil
}

func (cmd *SummarizeCmd) updateLocalTestStateKeeper(
	ctx context.Context,
	sk *data.PrePostFilterStateKeeper) error {

	return nil
}

func GetResultsMapFromList(resultsList []*data.TestResults) map[string][]*data.TestResults {
	keyToResultsMap := map[string][]*data.TestResults{}

	for _, result := range resultsList {
		if _, ok := keyToResultsMap[result.Key]; !ok {
			keyToResultsMap[result.Key] = []*data.TestResults{result}
		} else {
			keyToResultsMap[result.Key] = append(keyToResultsMap[result.Key], result)
		}
	}

	// sort by attempt
	for _, v := range keyToResultsMap {
		sort.Sort(data.TestResultList(v))
	}

	return keyToResultsMap
}

// Execute executes the command.
func (cmd *SummarizeCmd) Execute(ctx context.Context) error {
	var err error
	step, ctx := build.StartStep(ctx, "Summarize")
	defer func() { step.End(err) }()

	common.WriteAnyObjectToStepLog(ctx, step, cmd.AllTestResults, "all test results")

	for suite, testResults := range cmd.AllTestResults {
		step, ctx := build.StartStep(ctx, suite)
		defer func() { step.End(err) }()

		keyToResultsMap := GetResultsMapFromList(testResults)

		for key, resultsList := range keyToResultsMap {
			step, _ := build.StartStep(ctx, key)
			defer func() { step.End(err) }()

			links := []string{}
			for _, result := range resultsList {
				buildUrl := result.BuildUrl

				linkStr := "* "
				if result.Attempt > 0 {
					linkStr = fmt.Sprintf("%sretry #%d: ", linkStr, result.Attempt)
				}
				if buildUrl != "" {
					linkStr = fmt.Sprintf("%s[log link](%s), [task link](%s)", linkStr, result.Results.GetLogData().GetTesthausUrl(), buildUrl)
				}

				if linkStr != "* " {
					links = append(links, linkStr)
				}

				// CTPv1 does not display test level status. but keeping this commented out
				// for now if we want to introduce this new feature in ctpv2.
				// 	testResults, ok := result.Results.GetAutotestResults()["original_test"]
				// 	if !ok {
				// 		// the test results from trv2 should be here, if not, just skip
				// 		continue
				// 	}

				// 	for _, testCase := range testResults.GetTestCases() {
				// 		err = common.CreateStepWithStatus(ctx, testCase.GetName(), "", testCase.GetVerdict() != skylab_test_runner.Result_Autotest_TestCase_VERDICT_PASS, true)
				// 	}
			}
			if len(links) > 0 {
				step.SetSummaryMarkdown(strings.Join(links, "\n"))
			}

		}
	}

	// TODO: Make sure the step fails properly on test failure(s)
	return err
}

// NewSummarizeCmd returns a new SummarizeCmd
func NewSummarizeCmd() *SummarizeCmd {
	abstractCmd := interfaces.NewAbstractCmd(SummarizeCmdType)
	abstractSingleCmdByNoExecutor := &interfaces.AbstractSingleCmdByNoExecutor{AbstractCmd: abstractCmd}
	return &SummarizeCmd{AbstractSingleCmdByNoExecutor: abstractSingleCmdByNoExecutor}
}
