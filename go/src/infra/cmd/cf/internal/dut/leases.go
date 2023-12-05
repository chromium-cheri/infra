// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"fmt"
	"time"

	"infra/cmd/cf/internal/api"
	"infra/cmd/cf/internal/buildbucket"
	"infra/cmd/cf/internal/common"
	"infra/cmd/cf/internal/site"
	"infra/cmdsupport/cmdlib"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/cli"
	"google.golang.org/genproto/protobuf/field_mask"
)

const leasesCmd = "leases"

var leases = &subcommands.Command{
	UsageLine: fmt.Sprintf("%s [FLAGS...]", leasesCmd),
	ShortDesc: "print information on the current user's leases",
	LongDesc: `Print information on the current user's leases.

This command's behavior is subject to change without notice.
Do not build automation around this subcommand.`,
	CommandRun: func() subcommands.CommandRun {
		c := &leasesRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.printer.Register(&c.Flags)
		return c
	},
}

type leasesRun struct {
	subcommands.CommandRunBase
	includeFinished bool
	hoursBack       int64
	authFlags       authcli.Flags
	printer         common.CLIPrinter
}

func (c *leasesRun) Run(a subcommands.Application, _ []string, env subcommands.Env) int {
	if err := c.innerRun(a, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *leasesRun) innerRun(a subcommands.Application, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	currentUser, err := common.GetUserEmail(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	leasesBBClient, err := buildbucket.NewClient(ctx, site.Prod.DUTLeaserBuilder, site.Prod.BuildbucketService, c.authFlags)
	if err != nil {
		return err
	}
	fieldMask := &field_mask.FieldMask{Paths: []string{
		"builds.*.created_by",
		"builds.*.id",
		"builds.*.create_time",
		"builds.*.start_time",
		"builds.*.status",
		"builds.*.input",
		"builds.*.infra",
		"builds.*.tags",
	}}
	scheduledLeases, err := leasesBBClient.GetAllBuildsByUser(ctx, currentUser, &buildbucketpb.SearchBuildsRequest{
		Predicate: &buildbucketpb.BuildPredicate{
			Status: buildbucketpb.Status_SCHEDULED,
		},
		Fields: fieldMask,
	})
	if err != nil {
		return err
	}
	startedLeases, err := leasesBBClient.GetAllBuildsByUser(ctx, currentUser, &buildbucketpb.SearchBuildsRequest{
		Predicate: &buildbucketpb.BuildPredicate{
			Status: buildbucketpb.Status_STARTED,
		},
		Fields: fieldMask,
	})
	if err != nil {
		return err
	}
	// Display leases in order scheduled -> started -> cancelled.
	sortedLeaseBuilds := append(scheduledLeases, startedLeases...)

	var leaseInfoList api.LeaseInfoList
	for _, build := range sortedLeaseBuilds {
		leaseInfo := &api.LeaseInfo{Build: build}
		dutHostname := buildbucket.FindDimValInFinalDims("dut_name", build)
		if dutHostname != "" {
			leaseInfo.DUT, err = getDutInfo(ctx, dutHostname)
		}
		// If outputting the command as JSON, collect all lease info in a proto
		// message first, then print together as one JSON object.
		// Otherwise, just print each separately from this loop.
		// Swallow all errors from here on, since we have partial info to print.
		leaseInfoList.Leases = append(leaseInfoList.Leases, leaseInfo)
	}

	c.printer.WriteJSONStdout(leaseInfoList)

	return nil
}

// getRemainingMins gets the remaining minutes on a lease from a given
// dut_leaser Buildbucket build.
func getRemainingMins(build *buildbucketpb.Build) int64 {
	inputProps := build.GetInput().GetProperties().GetFields()
	leaseLengthMins := inputProps["lease_length_minutes"].GetNumberValue()
	status := build.GetStatus()
	switch status {
	case buildbucketpb.Status_SCHEDULED:
		// Lease hasn't started; full lease length remains.
		return int64(leaseLengthMins)
	case buildbucketpb.Status_STARTED:
		// Lease has started; subtract elapsed time from lease length.
		minsElapsed := time.Now().Sub(build.GetStartTime().AsTime()).Minutes()
		return int64(leaseLengthMins - minsElapsed)
	default:
		// Lease is finished; no time remains.
		return 0
	}
}
