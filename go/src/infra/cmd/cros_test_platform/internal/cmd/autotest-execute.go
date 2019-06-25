// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"

	"github.com/maruel/subcommands"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
	"infra/libs/skylab/autotest/dynamicsuite"
)

// AutotestExecute subcommand: Run a set of enumerated tests against autotest backend.
var AutotestExecute = &subcommands.Command{
	UsageLine: "autotest-execute -input_json /path/to/input.json -output_json /path/to/output.json",
	ShortDesc: "Run a set of enumerated tests against autotest backend.",
	LongDesc: `Run a set of enumerated tests against autotest backend.

	Placeholder only, not yet implemented.`,
	CommandRun: func() subcommands.CommandRun {
		c := &autotestExecuteRun{}
		c.addFlags()
		return c
	},
}

type autotestExecuteRun struct {
	commonExecuteRun
}

func (c *autotestExecuteRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.validateArgs(); err != nil {
		fmt.Fprintln(a.GetErr(), err.Error())
		c.Flags.Usage()
		return exitCode(err)
	}

	err := c.innerRun(a, args, env)
	if err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
	}
	return exitCode(err)
}

func (c *autotestExecuteRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	request, err := c.readRequest(c.inputPath)
	if err != nil {
		return err
	}

	if err := c.validateRequest(request); err != nil {
		return err
	}



	return fmt.Errorf("not yet implemented")
}

func (c *autotestExecuteRun) launch(request *steps.ExecuteRequest) (string, error) {
	dsArgs := dynamicsuite.Args{
		Board: request.RequestParams.SoftwareAttributes.BuildTarget.Name,
		// TODO(akeshet): Determine build from request parameters.
		Build: "",
		Model: request.RequestParams.HardwareAttributes.Model,
		// TODO(akeshet): Determine pool from request parameters, after remapping
		// to autotest pool namespace.
		Pool: "",
		ReimageAndRunArgs: c.reimageAndRunArgs(request),
	}
	
	_, err = dynamicsuite.NewRequest(dsArgs)
	if err != nil {
		return err
	}
}

func (c *autotestExecuteRun) reimageAndRunArgs(request *steps.ExecuteRequest) interface{} {
	testNames := make([]string, len(request.Enumeration.AutotestTests))
	for i, v := range request.Enumeration.AutotestTests {
		testNames[i] = v.Name
	}
	return map[string]interface{} {
		// test_names is in argument to reimage_and_run which, if provided, short
		// cuts the normal test enumeration code and replaces it with this list
		// of tests.
		// TODO(akeshet): Implement that behavior in autotest.
		"test_names": testNames,
	}
}

func (c *autotestExecuteRun) validateRequest(request *steps.ExecuteRequest) error {
	if err := c.validateRequest(request); err != nil {
		return err
	}

	// TODO(akeshet): Once the swarming proxy config message is defined, assert
	// that it is non-nil here for this request.

	return nil
}
