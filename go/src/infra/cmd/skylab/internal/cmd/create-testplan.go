// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"os"

	"github.com/golang/protobuf/jsonpb"
	"github.com/maruel/subcommands"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"

	"infra/cmd/skylab/internal/site"
)

var unmarshaller = jsonpb.Unmarshaler{AllowUnknownFields: true}

// CreateTestPlan subcommand: create a testplan task.
var CreateTestPlan = &subcommands.Command{
	UsageLine: `create-testplan [FLAGS...]`,
	ShortDesc: "create a testplan task",
	LongDesc: `Create a testplan task.

You must supply -pool, -image, and one of -board or -model.

This command does not wait for the task to start running.`,
	CommandRun: func() subcommands.CommandRun {
		c := &createTestPlanRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.createRunCommon.Register(&c.Flags)
		c.Flags.StringVar(&c.testplanPath, "plan-file", "", "Path to jsonpb-encoded test plan.")
		return c
	},
}

type createTestPlanRun struct {
	subcommands.CommandRunBase
	createRunCommon
	authFlags    authcli.Flags
	envFlags     envFlags
	testplanPath string
}

// validateArgs ensures that the command line arguments are
func (c *createTestPlanRun) validateArgs() error {
	if err := c.createRunCommon.ValidateArgs(c.Flags); err != nil {
		return err
	}
	if !c.buildBucket {
		return NewUsageError(c.Flags, "create-testplan only works with -bb=True")
	}

	return nil
}

func (c *createTestPlanRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

func (c *createTestPlanRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	e := c.envFlags.Env()

	if err := c.validateArgs(); err != nil {
		return err
	}

	recipeArgs, err := c.RecipeArgs()
	if err != nil {
		return err
	}

	testPlan, err := c.readTestPlan(c.testplanPath)
	if err != nil {
		return err
	}

	recipeArgs.TestPlan = testPlan

	return buildbucketRun(ctx, recipeArgs, e, c.authFlags, true, a.GetErr())
}

func (c *createTestPlanRun) readTestPlan(path string) (*test_platform.Request_TestPlan, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	testPlan := &test_platform.Request_TestPlan{}
	if err := unmarshaller.Unmarshal(file, testPlan); err != nil {
		return nil, err
	}

	return testPlan, nil
}
