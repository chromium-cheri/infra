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

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/exe"
	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
	"infra/chromium/compilator_watcher/internal/bb"
)

func main() {
	exe.Run(luciEXEMain, exe.WithZlibCompression(zlib.BestCompression))
}

// The exe.MainFn entry point for this luciexe binary.
//
func luciEXEMain(ctx context.Context, input *buildbucket_pb.Build, userArgs []string, send exe.BuildSender) (merr error) {
	input.Status = buildbucket_pb.Status_STARTED
	send()

	ca, err := parseArgs(userArgs)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		flag.PrintDefaults()
		return err
	}
	CompilatorID, err := strconv.ParseInt(ca.CompilatorID, 10, 64)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		flag.PrintDefaults()
		return err
	}
	ctx = setupLogging(ctx)
	waitForSwarmingPropOrEnd(ctx, input, CompilatorID, send)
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

type cliArgs struct {
	CompilatorID string
}

func parseArgs(args []string) (cliArgs, error) {
	ca := cliArgs{}

	flags := flag.NewFlagSet("myflags", flag.ContinueOnError)
	flags.StringVar(&ca.CompilatorID, "compilator", "", "Buildbucket ID of triggered compilator")
	if err := flags.Parse(args); err != nil {
		return ca, err
	}

	err := errors.NewMultiError()
	if ca.CompilatorID ==  "" {
		err = append(err, errors.Reason("compilator not passed in").Err())
		return ca, err
	}
	return ca, nil
	//return strconv.ParseInt(ca.CompilatorID, 10, 64)
}

func waitForSwarmingPropOrEnd(ctx context.Context, luciBuild *buildbucket_pb.Build, CompilatorID int64, send exe.BuildSender) {
	maxWaitSec := 60 * 60 * 2
	waitIntervalSec := 20

	bClient, err := bb.NewClient(ctx)
	if err != nil {
		return
	}

	for i := 0 ; i < maxWaitSec/waitIntervalSec; i+=waitIntervalSec{
		compBuild, err := bClient.GetBuild(ctx, CompilatorID)

			if err != nil {
				return
			}

		luciBuild.Steps = compBuild.Steps
		luciBuild.Status = compBuild.Status
		send()
		return
		// if lookForSwarmingProp or comp_build is complete return
	}
}

func lookForSwarmingProp(build *buildbucket_pb.Build) {
	// look for swarming hashes in build output properties
	return
}
