// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/result_flow/internal/message"
	"infra/cros/cmd/result_flow/internal/site"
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

	mClient, err := message.NewClient(ctx, c.envFlags.Env().CTP.PubSub)
	if err != nil {
		return errors.Annotate(err, "failed to create SubscriberClient").Err()
	}
	msgs, err := mClient.PullMessages()
	if err != nil {
		return errors.Annotate(err, "failed to pull messages from Pub/Sub").Err()
	}
	bIDs := message.ToBuildIDs(ctx, msgs)
	// c.bmsg = loadMessages(ctx, msgs)
	// TODO(linxinan): Next CL will call BB to get those builds.
	// At this stage, the subcommand print out the build ID pulled
	// from Pub/Sub.
	for _, bID := range bIDs {
		fmt.Fprintf(a.GetOut(), "Got Build ID: %d\n", bID)
	}
	if err = mClient.AckMessages(msgs); err != nil {
		return err
	}
	return mClient.Close()
}
