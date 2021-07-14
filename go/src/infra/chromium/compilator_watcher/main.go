// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/exe"
	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
	"infra/chromium/compilator_watcher/internal/bb"
)

func main() {
	exe.Run(luciEXEMain)
}

// The exe.MainFn entry point for this luciexe binary.
//
func luciEXEMain(ctx context.Context, input *buildbucket_pb.Build, userArgs []string, send exe.BuildSender) (merr error) {
	input.Status = buildbucket_pb.Status_STARTED
	send()

	CompilatorID, err := parseArgs(userArgs)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		flag.PrintDefaults()
		return err
	}
	ctx = setupLogging(ctx)
	waitForSwarmingPropOrEnd(input, CompilatorID, send)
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

func parseArgs(args []string) (int64, error) {
	if len(args) != 1 {
		err := errors.NewMultiError()
		err = append(err, errors.Reason("compilator build ID not passed in").Err())
		return nil, err
	}

	return strconv.ParseInt(args[0], 10, 64)
}

func waitForSwarmingPropOrEnd(luciBuild *buildbucket_pb.Build, CompilatorID int64, send exe.BuildSender) {
	counter := 0
	maxWaitSec := 60 * 60 * 2
	waitIntervalSec := 20

	bClient, err := bb.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	for i := 0 ; i < maxWaitSec/waitIntervalSec; i+=waitIntervalSec{
		comp_build, err = bClient.GetBuild(ctx, CompBuildID)

			if err != nil {
				return nil, err
			}

		luciBuild.steps = comp_build.steps
		luciBuild.status = comp_build.status
		send()
		// if lookForSwarmingProp or comp_build is complete return
	}
}

func lookForSwarmingProp(build *buildbucket_pb.Build) {
	// look for swarming hashes in build output properties
	return
}
