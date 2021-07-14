// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/exe"
	"go.chromium.org/luci/auth/client/authcli"
)

func main() {
	exe.Run(luciEXEMain)
}

// The exe.MainFn entry point for this luciexe binary.
//
func luciEXEMain(ctx context.Context, input *bbpb.Build, userArgs []string, send exe.BuildSender) (merr error) {
	input.Status = bbpb.Status_STARTED
	send()

	ca, err := parseArgs(userArgs)
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		flag.PrintDefaults()
		return err
	}
	ctx = setupLogging(ctx)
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

func parseArgs(args []string) (cliArgs, error) {
	ca := cliArgs{}

	fs := flag.NewFlagSet("compilator_watcher", flag.ContinueOnError)
	fs.StringVar(&ca.CompBuildID, "compilator_build_id", "", "Buildbucket ID of triggered compilator.")
	if err := fs.Parse(args); err != nil {
		return ca, err
	}

	errs := errors.NewMultiError()
	if ca.CompBuildID == "" {
		errs = append(errs, errors.Reason("-compilator_build_id not specified").Err())
	}

	if errs.First() != nil {
		return ca, errs
	}
	return ca, nil
}

func waitForSwarmingPropOrEnd(ctx context.Context, CompBuildID int64) {
	counter := 0
	maxWaitSec := 60 * 60 * 2
	waitIntervalSec := 20

	bClient, err := bb.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	for i := 0 ; i < maxWaitSec/waitIntervalSec; i+=waitIntervalSec{
		build, err = bClient.GetBuild(ctx, CompBuildID)

			if err != nil {
				return nil, err
			}
		
	}
}

func lookForSwarmingProp(build *bbpb.Build) {

}
