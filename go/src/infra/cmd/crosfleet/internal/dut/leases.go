// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"fmt"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
	"strings"

	"infra/cmd/crosfleet/internal/buildbucket"
	"infra/cmd/crosfleet/internal/common"
	"infra/cmd/crosfleet/internal/site"
	"infra/cmdsupport/cmdlib"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/cli"
	"google.golang.org/genproto/protobuf/field_mask"
)

var leases = &subcommands.Command{
	UsageLine: "leases [FLAGS...]",
	ShortDesc: "print information on the current user's leases",
	LongDesc: `Print information on the current user's leases.

This command's behavior is subject to change without notice.
Do not build automation around this subcommand.`,
	CommandRun: func() subcommands.CommandRun {
		c := &leasesRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.full, "full", false, "Output full DUT/servo info for each lease.")
		c.Flags.BoolVar(&c.json, "json", false, "Format output as JSON.")
		c.Flags.BoolVar(&c.includeFinished, "include-finished", false, "Include finished builds.")
		c.Flags.Int64Var(&c.hoursBack, "hours-back", maxLeaseLengthMinutes/60, `Max time since lease finished. Only applies if including finished leases in the search 
via the -include-finished flag.`)
		return c
	},
}

type leasesRun struct {
	subcommands.CommandRunBase
	full            bool
	json            bool
	includeFinished bool
	hoursBack       int64
	authFlags       authcli.Flags
	envFlags        common.EnvFlags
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
	var ufsClient ufsapi.FleetClient
	if c.full {
		var err error
		ufsClient, err = newUFSClient(ctx, c.envFlags.Env().UFSService, &c.authFlags)
		if err != nil {
			return err
		}
	}
	currentUser, err := common.GetUserEmail(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	leasesBBClient, err := buildbucket.NewClient(ctx, c.envFlags.Env().DUTLeaserBuilder, c.envFlags.Env().BuildbucketService, c.authFlags)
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

	if c.includeFinished {
		finishedLeases, err := leasesBBClient.GetAllBuildsByUser(ctx, currentUser, &buildbucketpb.SearchBuildsRequest{
			Predicate: &buildbucketpb.BuildPredicate{
				Status: buildbucketpb.Status_ENDED_MASK,
				CreateTime: &buildbucketpb.TimeRange{
					StartTime: common.OffsetTimestamp(-60 * c.hoursBack),
				},
			},
			Fields: fieldMask,
		})
		if err != nil {
			return err
		}
		sortedLeaseBuilds = append(sortedLeaseBuilds, finishedLeases...)
	}

	var leaseInfoList []string
	for _, build := range sortedLeaseBuilds {
		dutHostname := buildbucket.FindDimValInFinalDims("dut_name", build)
		var fullDUTInfo string
		if dutHostname != "" && c.full {
			fullDUTInfo, err = dutInfo(ctx, ufsClient, c.json, dutHostname)
			if err != nil {
				return err
			}
		}

		var leaseInfo string
		if c.json {
			leaseInfo = fmt.Sprintf("{\"LeaseBuild\": %s", protoJSON(build))
			if dutHostname != "" && c.full {
				leaseInfo += fmt.Sprintf(",\n\"DUTInfo\": %s", fullDUTInfo)
			}
			leaseInfo += "}"
		} else {
			leaseInfo = fmt.Sprintf("LEASE_TASK=%s\nSTATUS=%s", leasesBBClient.BuildURL(build.Id), build.Status)
			if dutHostname != "" {
				if c.full {
					leaseInfo += fmt.Sprintf("\n%s", fullDUTInfo)
				} else {
					leaseInfo += fmt.Sprintf("\nDUT_HOSTNAME=%s.cros", dutHostname)
				}
			}
		}
		leaseInfoList = append(leaseInfoList, leaseInfo)
	}
	if c.json {
		fmt.Fprintf(a.GetOut(), "[%s]\n", strings.Join(leaseInfoList, ",\n"))
	} else {
		fmt.Fprintf(a.GetOut(), "%s\n\n", strings.Join(leaseInfoList, "\n\n"))
	}

	return nil
}
