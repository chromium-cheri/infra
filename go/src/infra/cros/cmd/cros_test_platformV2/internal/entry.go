// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package internal

import (
	"context"

	"infra/cros/cmd/cros_test_platformV2/executor"

	parsers "infra/cros/cmd/cros_test_platformV2/tools"
	"infra/cros/cmd/cros_test_platformV2/tools/crostoolrunner"

	"infra/cros/cmd/cros_test_runner/common"

	"fmt"

	"go.chromium.org/chromiumos/config/go/test/api"
)

func Execute(inputPath string) (*api.TestSuite, error) {
	// Flow:
	// Get request
	request, _ := parsers.ReadInput(inputPath)
	resp := &api.TestSuite{}

	ctx := context.Background()
	// Build Exectors. Right now do CTRv2 + Both filters.
	// Note: the filter impls are currently nil.
	ctr := createCtr(ctx)
	executors, _ := buildExecutors(request, ctr, resp)

	// Run the same commands for each
	for _, executor := range executors {
		// For CTR, init = start Server async. For services it will be pull/prep container
		err := executor.Execute(ctx, "init")
		// Gcloud auth for CTR (kinda odd...). For services, it will be `run`
		err = executor.Execute(ctx, "run")
		if err != nil {
			fmt.Println("Error")
		}
	}

	// After all execs are run, stop them all. TODO, this probably needs to be a bit smarter defered.
	for _, executor := range executors {
		err := executor.Execute(ctx, "stop")

		if err != nil {
			fmt.Println("Error")
		}
	}

	return nil, nil

}
func createCtr(ctx context.Context) *crostoolrunner.CrosToolRunner {
	ctrCipd := crostoolrunner.CtrCipdInfo{
		Version:        "latest",
		CtrCipdPackage: common.CtrCipdPackage,
	}
	return &crostoolrunner.CrosToolRunner{CtrCipdInfo: ctrCipd}
}

func buildExecutors(req *api.CTPRequest2, ctr *crostoolrunner.CrosToolRunner, resp *api.TestSuite) ([]executor.Executor, error) {
	execs := []executor.Executor{}

	ctrExec := executor.NewCtrExecutor(ctr)
	execs = append(execs, ctrExec)
	// Actual Filters
	execs = append(execs, executor.NewKarbonExecutor(ctr, resp))
	execs = append(execs, executor.NewKoffeeExecutor(ctr, resp))

	//Can expand to more as needed.
	return execs, nil
}
