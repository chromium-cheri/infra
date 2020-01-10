// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"infra/cmd/cros_test_platform/internal/execution/bb"

	"github.com/golang/protobuf/jsonpb"
	structpb "github.com/golang/protobuf/ptypes/struct"
	"github.com/maruel/subcommands"
	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/cli"

	"go.chromium.org/luci/auth/client/authcli"
)

// TestBBLib subcommand: Create the backfill request for the current run.
var TestBBLib = &subcommands.Command{
	UsageLine: "test-bb-lib [-schedule] [-get]",
	ShortDesc: "Test the bb lib.",
	LongDesc:  `Test the bb lib.`,
	CommandRun: func() subcommands.CommandRun {
		c := &testBBLibRun{}
		c.Flags.BoolVar(&c.schedule, "schedule", false, "Test scheduling builds")
		c.Flags.BoolVar(&c.get, "get", false, "Test getting builds.")
		return c
	},
}

type testBBLibRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags

	schedule bool
	get      bool
}

func (c *testBBLibRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	err := c.innerRun(a, args, env)
	if err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
	}
	return exitCode(err)
}

func (c *testBBLibRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	ctx = setupLogging(ctx)
	bbc, err := bb.NewClient(ctx, "cr-buildbucket.appspot.com")
	if err != nil {
		return err
	}
	if c.schedule {
		err = scheduleTest(ctx, bbc)
		if err != nil {
			return err
		}
	}
	if c.get {
		err = getTest(ctx, bbc)
		if err != nil {
			return err
		}
	}
	return nil
}

func scheduleTest(ctx context.Context, bbc bb.Client) error {
	reqString := `{
	"request": {
		"test": {
			"autotest": {
				"isClientTest": true,
				"name": "dummy_Pass"
			}
		}
	}
}`
	reqStruct := &structpb.Struct{}
	jsonpb.UnmarshalString(reqString, reqStruct)
	bbReq := &buildbucket_pb.ScheduleBuildRequest{
		Builder: &buildbucket_pb.BuilderID{
			Project: "chromeos",
			Bucket:  "test_runner",
			Builder: "test_runner-dev",
		},
		Properties: reqStruct,
		Dimensions: []*buildbucket_pb.RequestedDimension{
			{
				Key:   "label-pool",
				Value: "DUT_POOL_QUOTA",
			},
			{
				Key:   "label-model",
				Value: "blooglet",
			},
		},
	}
	b, err := bbc.ScheduleBuild(ctx, bbReq)
	if err != nil {
		return err
	}
	fmt.Printf("Build: %v", b)
	return nil
}

func getTest(ctx context.Context, bbc bb.Client) error {
	fmt.Println("get")

	b, err := bbc.GetBuild(ctx, 8891619220609885968)
	if err != nil {
		return err
	}
	fmt.Printf("Build: %v", b)
	return nil
}
