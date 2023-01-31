// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package test

import (
	"context"
	"fmt"

	"github.com/maruel/subcommands"

	"infra/appengine/crosskylabadmin/site"
	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/satlab/internal/google.golang.org/google/chromeos/moblab"

	"go.chromium.org/chromiumos/platform/dev-util/src/chromiumos/ctp/builder"
	"google.golang.org/api/option"
	moblabpb "google.golang.org/genproto/googleapis/chromeos/moblab/v1beta1"
)

// RunSuiteCmd is the implementation of the "satlab run suite" command.
var RunSuiteCmd = &subcommands.Command{
	UsageLine: "suite [options ...]",
	ShortDesc: "execute a test suite",
	CommandRun: func() subcommands.CommandRun {
		c := &runSuite{}
		registerRunSuiteFlags(c)
		return c
	},
}

// DeleteDUT holds the arguments that are needed for the delete DUT command.
type runSuite struct {
	runSuiteFlags
	// Satlab-specific fields, if any exist, go here.
}

// Run attempts to delete a DUT and returns an exit status.
func (c *runSuite) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// InnerRun is the implementation of the delete command.
func (c *runSuite) innerRun(a subcommands.Application, positionalArgs []string, env subcommands.Env) error {

	if c.board != "" && c.milestone != "" && c.build != "" {
		image := fmt.Sprintf("%s-local/R%s-%s \n", c.board, c.milestone, c.build)
		ctx := context.Background()

		// c, err := moblab.NewBuildClient(ctx, option.WithCredentialsFile("/config/service_account2.json"))
		c, err := moblab.NewBuildClient(ctx, option.WithCredentialsFile("/home/satlab/keys/moblab_peng_service_account.json"))
		if err != nil {
			return fmt.Errorf("moblab.NewBuildClient: %v", err)
		}
		name := "buildTargets/coral/models/nasher/builds/12105.67.0/artifacts/chromeos-moblab-peng-staging"
		req := &moblabpb.StageBuildRequest{Name: name}

		op, err := c.StageBuild(ctx, req)
		if err != nil {
			return fmt.Errorf("moblab.NewBuildClient: %v", err)
		}

		resp, err := op.Wait(ctx)
		if err != nil {
			// TODO: Handle error.
		}
		_ = resp

		// To run a test, use builder.TestPlanForTests
		tp := builder.TestPlanForSuites([]string{"rlz"})

		// Minimum required fields; see CTPBuilder object for full reference
		ctp := &builder.CTPBuilder{
			Image:       "zork-release/R107-15117.103.0",
			Board:       "zork",
			Pool:        "xolabs-satlab",
			TestPlan:    tp,
			AuthOptions: &site.DefaultAuthOptions,
		}
		b, err := ctp.ScheduleCTPBuild(ctx)
		if err != nil {
			return fmt.Errorf("ctp.ScheduleCTPBuild: %v", err)
		}
		fmt.Println("buildbucket results: ", b)
		fmt.Println("image: ", image)
	}

	return nil

}
