// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"compress/zlib"
	"context"
	"flag"
	"strconv"
	"time"

	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/buildbucket/protoutil"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/data/stringset"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/exe"
	"google.golang.org/protobuf/types/known/timestamppb"
	"infra/chromium/compilator_watcher/internal/bb"
)

const swarmingTriggerPropsStepName = "swarming trigger properties"
const swarmingOutputPropKey = "swarming_trigger_properties"
const swarmingPhase = "getSwarmingTriggerProps"
const localTestPhase = "getLocalTests"

func main() {
	exe.Run(luciEXEMain, exe.WithZlibCompression(zlib.BestCompression))
}

// The exe.MainFn entry point for this luciexe binary.
func luciEXEMain(ctx context.Context, input *buildbucket_pb.Build, userArgs []string, send exe.BuildSender) (err error) {
	ctx = logging.SetLevel(ctx, logging.Info)

	// This enforces the triggered sub_build to have an INFRA_FAILURE
	// status
	defer func() {
		err = processErr(ctx, err, input, send)
	}()

	input.Status = buildbucket_pb.Status_STARTED
	input.StartTime = timestamppb.New(clock.Now(ctx))
	send()
	compilatorID, phase, err := parseArgs(userArgs)
	if err != nil {
		return err
	}

	err = copySteps(ctx, input, compilatorID, send, phase)
	if err != nil {
		if errors.Unwrap(err) == context.Canceled {
			return nil
		}
		return err
	}
	send()
	return nil
}

func parseArgs(args []string) (buildID int64, phase string, err error) {
	fs := flag.NewFlagSet("f1", flag.ContinueOnError)

	compBuildId := fs.String("compilator-id", "", "Buildbucket ID of triggered compilator")
	getSwarmingTriggerProps := fs.Bool("get-swarming-trigger-props", false, "Sub-build will report steps up to `swarming trigger properties`")
	getLocalTests := fs.Bool("get-local-tests", false, "Sub-build will report steps of local tests")

	if err := fs.Parse(args); err != nil {
		return 0, "", err
	}

	errs := errors.NewMultiError()
	if (!*getSwarmingTriggerProps && !*getLocalTests) || (*getSwarmingTriggerProps && *getLocalTests) {
		errs = append(errs, errors.Reason(
			"Only one of --get-swarming-trigger-props or --get-local-tests is required").Err())
	}
	if *compBuildId == "" {
		errs = append(errs, errors.Reason("compilator-id is required").Err())
	}
	if errs.First() != nil {
		return 0, "", errs
	}

	phase = localTestPhase
	if *getSwarmingTriggerProps {
		phase = swarmingPhase
	}

	convertedCompBuildID, err := strconv.ParseInt(*compBuildId, 10, 64)
	if err != nil {
		return 0, "", err
	}
	return convertedCompBuildID, phase, nil
}

var hideCompSteps = stringset.NewFromSlice(
	"setup_build", "report builders", "use rts: False", "use rts: True",
	"gclient config", "gerrit fetch current CL info", "bot_update",
	"gclient runhooks", "set_output_gitiles_commit", "read test spec",
	"get compile targets for scripts", "git diff to analyze patch",
	"create .code-coverage",
)

func getLatestBuildStepName(build *buildbucket_pb.Build) string {
	buildSteps := build.GetSteps()
	buildStepsLen := len(buildSteps)
	if buildStepsLen > 0 {
		return buildSteps[buildStepsLen-1].GetName()
	} else {
		return ""
	}
}

func updateFilteredSteps(
	luciBuild *buildbucket_pb.Build,
	compBuild *buildbucket_pb.Build,
	phase string) {
	if phase == swarmingPhase {
		luciBuild.Steps = getStepsUntilSwarmingTriggerProps(compBuild)
	} else {
		luciBuild.Steps = getStepsAfterSwarmingTriggerProps(compBuild)
	}
}

func getStepsUntilSwarmingTriggerProps(
	compBuild *buildbucket_pb.Build) []*buildbucket_pb.Step {
	var filteredSteps []*buildbucket_pb.Step
	for _, compBuildStep := range compBuild.GetSteps() {
		name := compBuildStep.GetName()

		if !hideCompSteps.Has(name) {
			filteredSteps = append(filteredSteps, compBuildStep)
		}
		if name == swarmingTriggerPropsStepName {
			break
		}
	}
	return filteredSteps
}

func getStepsAfterSwarmingTriggerProps(
	compBuild *buildbucket_pb.Build) []*buildbucket_pb.Step {
	var filteredSteps []*buildbucket_pb.Step
	compBuildSteps := compBuild.GetSteps()

	foundSwarmingTriggerPropsStep := false
	for i := 0; i < len(compBuildSteps); i++ {
		name := compBuildSteps[i].GetName()
		foundSwarmingTriggerPropsStep = name == swarmingTriggerPropsStepName

		if foundSwarmingTriggerPropsStep && i+1 < len(compBuildSteps) {
			filteredSteps = compBuildSteps[i+1:]
			break
		}
	}
	return filteredSteps
}

func writeCompBuildInfo(
	luciBuild *buildbucket_pb.Build,
	compBuild *buildbucket_pb.Build,
	send exe.BuildSender) error {
	err := exe.WriteProperties(
		luciBuild.Output.Properties,
		map[string]interface{}{
			"compBuildStatus":          compBuild.GetStatus(),
			"compBuildSummaryMarkdown": compBuild.GetSummaryMarkdown(),
		})
	if err != nil {
		return err
	}
	send()
	return nil
}

func processErr(ctx context.Context, err error, luciBuild *buildbucket_pb.Build, send exe.BuildSender) error {
	err = exe.InfraErrorTag.Apply(err)

	luciBuild.EndTime = timestamppb.New(clock.Now(ctx))
	if errors.Unwrap(err) == context.DeadlineExceeded {
		luciBuild.SummaryMarkdown = "Timeout waiting for compilator build"
	}
	send()
	return err
}

var maxWaitDuration = 2 * time.Hour
var waitIntervalDuration = 10 * time.Second

func copySteps(ctx context.Context, luciBuild *buildbucket_pb.Build, compilatorID int64, send exe.BuildSender, phase string) error {

	bClient, err := bb.NewClient(ctx)
	if err != nil {
		return err
	}

	cctx, cancel := clock.WithTimeout(ctx, maxWaitDuration)
	defer cancel()

	var latestCompBuildStepName = ""

	for {
		compBuild, err := bClient.GetBuild(ctx, compilatorID)

		if err != nil {
			return err
		}

		maybeLatestCompStepName := getLatestBuildStepName(compBuild)
		if maybeLatestCompStepName != latestCompBuildStepName {
			latestCompBuildStepName = maybeLatestCompStepName
			updateFilteredSteps(luciBuild, compBuild, phase)
			send()
		}

		if phase == swarmingPhase {
			if swarmingProps, ok := compBuild.GetOutput().GetProperties().GetFields()[swarmingOutputPropKey]; ok {
				err := exe.WriteProperties(
					luciBuild.Output.Properties,
					map[string]interface{}{
						swarmingOutputPropKey: swarmingProps,
					})
				if err != nil {
					return err
				}
				send()
			}
		}

		if protoutil.IsEnded(compBuild.Status) {
			err := writeCompBuildInfo(luciBuild, compBuild, send)
			if err != nil {
				return err
			}

			luciBuild.Status = buildbucket_pb.Status_SUCCESS
			luciBuild.EndTime = timestamppb.New(clock.Now(ctx))
			send()
			return nil
		}
		if tr := clock.Sleep(cctx, waitIntervalDuration); tr.Err != nil {
			return tr.Err
		}
	}
}
