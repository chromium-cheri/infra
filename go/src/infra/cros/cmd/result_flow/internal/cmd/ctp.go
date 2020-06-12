// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"

	"cloud.google.com/go/pubsub"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/result_flow/internal/bb"
	"infra/cros/cmd/result_flow/internal/message"
	"infra/cros/cmd/result_flow/internal/site"
	"infra/cros/cmd/result_flow/internal/transform"

	pb "go.chromium.org/luci/buildbucket/proto"
)

// CTP subcommand: process a CTP build and uploads its metadata.
var CTP = &subcommands.Command{
	UsageLine: `ctp [FLAGS...]`,
	ShortDesc: "Upload CTP Build data to Bigquery",
	LongDesc: `ctp command catches a set of CTP builds, and
	uploads the build data to Bigquery in the format of
	test_platform/analytics/TestPlanRun.`,
	CommandRun: func() subcommands.CommandRun {
		c := &ctpFlowRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		return c
	},
}

type ctpFlowRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags

	bIDs   []int64
	bmsg   map[int64]*pubsub.Message
	bbuild map[int64]*pb.Build
}

func (c *ctpFlowRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *ctpFlowRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)

	m, err := message.NewClient(ctx, c.envFlags.Env().CTP.PubSub)
	if err != nil {
		return errors.Annotate(err, "failed to create pub/sub client").Err()
	}
	msgs, err := m.PullMessages()
	if err != nil {
		return errors.Annotate(err, "failed to pull Build IDs from Pub/Sub").Err()
	}
	c.bmsg = loadMessages(ctx, msgs)
	c.bIDs = getBuildIDList(c.bmsg)

	authOpts, err := c.authFlags.Options()
	if err != nil {
		return errors.Annotate(err, "failed to initialize Buildbucket client").Err()
	}
	bc, err := bb.NewResultFlowBBClient(
		ctx,
		c.envFlags.Env().CTP.BB,
		c.envFlags.Env().CTP.Fields,
		authOpts,
	)
	if err != nil {
		return errors.Annotate(err, "failed to create Buildbucket client").Err()
	}
	builds, err := bc.GetTargetBuilds(c.bIDs)
	if err != nil {
		return errors.Annotate(err, "failed to call Buildbucket").Err()
	}
	c.bbuild = loadBuilds(ctx, builds)

	// TODO(linxinan): Next CL will call BB to get those builds.
	// At this stage, the subcommand print out the build ID and
	// its status from Buildbucket.
	fmt.Fprintf(a.GetOut(), "Get below builds from Buildbucket: \n")
	for bID, build := range c.bbuild {
		fmt.Fprintf(a.GetOut(), "CTP build %d, status: %s\n", bID, build.Status)
		cBuild, err := transform.LoadRawBuildBucketResp(ctx, build)
		if err != nil {
			logging.Errorf(ctx, "Failed to extract data from build: %v", err)
		}
		for _, t := range cBuild.ToTestPlanRuns(ctx) {
			fmt.Fprintf(a.GetOut(), "CTP build %d: %v", bID, t)
		}
		c.bmsg[bID].Ack()
	}
	return nil
}
