// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"compress/zlib"
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/exe"
	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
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
//
func luciEXEMain(ctx context.Context, input *buildbucket_pb.Build, userArgs []string, send exe.BuildSender) (merr error) {
	input.Status = buildbucket_pb.Status_STARTED
	send()
	CompilatorID, phase, err := parseArgs(userArgs)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		flag.PrintDefaults()
		return err
	}

	ctx = setupLogging(ctx)
	err = copySteps(ctx, input, CompilatorID, send, phase)
	if err != nil {
		logApplicationError(ctx, err)
		return err
	}
	send()
	fmt.Println("exit")
	return
}

func setupLogging(ctx context.Context) context.Context {
	return logging.SetLevel(ctx, logging.Info)
}

// logApplicationError logs the error returned to the entry function of an
// application.
func logApplicationError(ctx context.Context, err error) {
	errors.Log(ctx, err)
	// Also log to error stream, since logs are directed at the main output
	// stream.
	fmt.Fprintf(os.Stderr, "%s\n", err)
}

func parseArgs(args []string) (int64, string, error) {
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
		errs = append(errs, errors.Reason(
			"compilator-id is required").Err())
	}
	if errs.First() != nil {
		return 0, "", errs
	}

	phase := ""
	if *getSwarmingTriggerProps {phase = swarmingPhase} else {
		phase = localTestPhase
	}
	
	convertedCompBuildID, err := strconv.ParseInt(*compBuildId, 10, 64)
	if err != nil {
		return 0, "", err
	}
	return convertedCompBuildID, phase, nil
}

func isFinal(status buildbucket_pb.Status) bool {
	return (status & buildbucket_pb.Status_ENDED_MASK) == buildbucket_pb.Status_ENDED_MASK
}

var hideCompSteps = map[string]bool{
	"setup_build": true,
	"report builders": true,
	"use rts: False": true,
	"use rts: True": true,
	"gclient config": true,
	"gerrit fetch current CL info": true,
	"bot_update": true,
	"gclient runhooks (with patch)": true,
	"set_output_gitiles_commit": true,
}

func getLatestBuildStepName(build *buildbucket_pb.Build) string {
	buildSteps := build.GetSteps()
	buildStepsLen := len(buildSteps)
	if buildStepsLen > 0 {
		return buildSteps[buildStepsLen - 1].GetName()
	} else {return ""}
}

func updateFilteredSteps(
	luciBuild *buildbucket_pb.Build,
	compBuild *buildbucket_pb.Build,
	phase string) {
	var filteredSteps []*buildbucket_pb.Step
	if phase == swarmingPhase {
		filteredSteps = getStepsUntilSwarmingTriggerProps(luciBuild, compBuild)
	} else {
		filteredSteps = getStepsAfterSwarmingTriggerProps(luciBuild, compBuild)
	}

	luciBuild.Steps = filteredSteps
}

func getStepsUntilSwarmingTriggerProps(
	luciBuild *buildbucket_pb.Build,
	compBuild *buildbucket_pb.Build) []*buildbucket_pb.Step {
	var filteredSteps []*buildbucket_pb.Step
	compBuildSteps := compBuild.GetSteps()
	for i := 0; i < len(compBuildSteps); i++ {
		name := compBuildSteps[i].GetName()

		if _, ok := hideCompSteps[name]; !ok {
			filteredSteps = append(filteredSteps, compBuildSteps[i])
		}
		if (name == "swarming trigger properties") {
			break
		}
	}
	return filteredSteps
}

func getStepsAfterSwarmingTriggerProps(
	luciBuild *buildbucket_pb.Build,
	compBuild *buildbucket_pb.Build) []*buildbucket_pb.Step {
	var filteredSteps []*buildbucket_pb.Step
	compBuildSteps := compBuild.GetSteps()

	var foundSwarmingTriggerPropsStep = false
	for i := 0; i < len(compBuildSteps); i++ {
		name := compBuildSteps[i].GetName()
		foundSwarmingTriggerPropsStep = name == swarmingTriggerPropsStepName

		if foundSwarmingTriggerPropsStep && i+1 < len(compBuildSteps){
			filteredSteps = compBuildSteps[i:]
			break
		}
	}
	return filteredSteps
}

func writeCompBuildInfo(
	luciBuild *buildbucket_pb.Build,
	compBuild *buildbucket_pb.Build,
	send exe.BuildSender) error {
	fmt.Println(luciBuild.Output.Properties)
	fmt.Println("writeCompBuildInfo")
	err := exe.WriteProperties(
		luciBuild.Output.Properties,
		map[string]interface{}{
			"compBuildStatus": int(compBuild.GetStatus()),
			"compBuildSummaryMarkdown": compBuild.GetSummaryMarkdown(),
			"compBuildId": int(compBuild.GetId()),
		})
	if err != nil {
		return err}
	send()
	return nil
}

func processErr(err error, luciBuild *buildbucket_pb.Build, send exe.BuildSender) error {
	luciBuild.Status = buildbucket_pb.Status_INFRA_FAILURE
	send()
	fmt.Println(err)
	return err
}

const maxWaitSec = 60 * 60 * 2
const waitIntervalSec = 10

func copySteps(ctx context.Context, luciBuild *buildbucket_pb.Build, CompilatorID int64, send exe.BuildSender, phase string) error {

	bClient, err := bb.NewClient(ctx)
	if err != nil {
		return processErr(err, luciBuild, send)
	}

	var latestCompBuildStepName = ""
	for i := 0 ; i < maxWaitSec; i+=waitIntervalSec{
		compBuild, err := bClient.GetBuild(ctx, CompilatorID)

		if err != nil {
			return processErr(err, luciBuild, send)
		}

		maybeLatestCompStepName := getLatestBuildStepName(compBuild)
		if maybeLatestCompStepName != latestCompBuildStepName {
			latestCompBuildStepName = maybeLatestCompStepName
			updateFilteredSteps(luciBuild, compBuild, phase)
			send()
		}

		if phase == swarmingPhase && foundSwarmingProps(compBuild) {
			fmt.Println("found swarming props")
			swarmingProps := compBuild.GetOutput().GetProperties().GetFields()[swarmingOutputPropKey]

			err := exe.WriteProperties(
				luciBuild.Output.Properties,
				map[string]interface{}{
					swarmingOutputPropKey: swarmingProps,
				})
			if err != nil {
				return processErr(err, luciBuild, send)
			}

			err = writeCompBuildInfo(luciBuild, compBuild, send)
			if err != nil {
				return processErr(err, luciBuild, send)
			}

			luciBuild.Status = buildbucket_pb.Status_SUCCESS
			send()
			fmt.Println("hello")
			return nil
		}

		if isFinal(compBuild.Status) {
			err := writeCompBuildInfo(luciBuild, compBuild, send)
			if err != nil {
				return processErr(err, luciBuild, send)
			}

			luciBuild.Status = buildbucket_pb.Status_SUCCESS
			send()
			return nil
		}
		time.Sleep(waitIntervalSec * time.Second)
		}
		luciBuild.Status = buildbucket_pb.Status_INFRA_FAILURE
		luciBuild.SummaryMarkdown = "Timeout waiting for compilator build"
		send()
		return nil
}

func foundSwarmingProps(build *buildbucket_pb.Build) bool {
	// look for swarming hashes in build output properties
	if op := build.GetOutput().GetProperties().GetFields(); op != nil {
		for k := range op {
			fmt.Printf("key[%s]\n", k)
		}
		_, ok := op[swarmingOutputPropKey]; return ok
	}
	return false
}
