// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tasks contains the subcommands for managing tasks related to DUTs.
// This file specifically implements the repair-duts-admin-lib subcommand
// using the admin task library.
package tasks

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	"go.chromium.org/infra/cmd/shivas/site"
	"go.chromium.org/infra/cmd/shivas/utils"
	"go.chromium.org/infra/libs/fleet/admintask"
	"go.chromium.org/infra/libs/skylab/buildbucket"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
)

// command to repair DUTs using the admin task library.
type repairDutsAdminLib struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	onlyVerify    bool // runs only verify actions instead of full repair
	latestVersion bool // uses the latest version of CIPD when scheduling. By default use prod.
	deepRepair    bool
	bbBucket      string
	bbBuilder     string
}

// subcommands.Command definition
var RepairDutsAdminLibCmd = &subcommands.Command{
	UsageLine: "repair-duts-admin-lib <dut_name1> ...",
	ShortDesc: "Repair the DUT by name using the new admin task library",
	LongDesc: `Repair the DUT by name using the new admin task library.
	./shivas repair-duts-admin-lib <dut_name1> ...
	Schedule a swarming Repair task to the DUT to try to recover/verify it using the shared admin task library.`,
	CommandRun: func() subcommands.CommandRun {
		c := &repairDutsAdminLib{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.onlyVerify, "verify", false, "Run only verify actions.")
		c.Flags.BoolVar(&c.latestVersion, "latest", false, "Use latest version of CIPD when scheduling. By default use prod.")
		c.Flags.BoolVar(&c.deepRepair, "deep", false, "Use deep-repair task when scheduling a task.")
		c.Flags.StringVar(&c.bbBucket, "bucket", "labpack_runner", "Buildbucket bucket to use.")
		c.Flags.StringVar(&c.bbBuilder, "builder", "repair", "Buildbucket builder to use.")
		return c
	},
}

// executes the repair-duts-admin-lib subcommand
func (c *repairDutsAdminLib) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// core logic for the repair-duts-admin-lib subcommand
// creates clients, prepares environment, schedules tasks, prints links to swarming UI
func (c *repairDutsAdminLib) innerRun(a subcommands.Application, args []string, env subcommands.Env) (err error) {
	if len(args) == 0 {
		return errors.Reason("at least one hostname has to be provided").Err()
	}
	ctx := cli.GetContext(a, c, env)
	ns, err := getNamespace(&c.envFlags)
	if err != nil {
		return err
	}

	ctx = utils.SetupContext(ctx, ns)
	e := c.envFlags.Env()
	prpcOpts := site.DefaultPRPCOptions(c.envFlags)

	hc, err := buildbucket.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}

	bc, err := buildbucket.NewClient(ctx, hc, prpcOpts)
	if err != nil {
		return err
	}

	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: prpcOpts,
	})

	authOpts, err := c.authFlags.Options()
	if err != nil {
		return errors.Annotate(err, "getting auth opts").Err()
	}
	sharedEnv := admintask.Env{
		AdminService:        e.AdminService,
		UnifiedFleetService: e.UnifiedFleetService,
		SwarmingService:     e.SwarmingService,
		Namespace:           ns,
		PRPCOptions:         prpcOpts,
		AuthOptions:         authOpts,
	}

	// batch link for all scheduled tasks
	sessionTag := fmt.Sprintf("admin-session:%s", uuid.New().String())
	for _, dutName := range args {
		hive := ufsUtil.GetHiveForDut(dutName, utils.GetHive(ctx, ic, dutName))
		builderName, taskName := c.getBuilderAndTaskName()

		options := admintask.AutorepairOptions{
			Version:       admintask.CIPDVersionProd,
			TaskName:      taskName,
			BuilderName:   builderName,
			BuilderBucket: c.bbBucket,
			AllowRecovery: !c.onlyVerify,
		}
		if c.latestVersion {
			options.Version = admintask.CIPDVersionLatest
		}

		url, err := admintask.ScheduleAutorepairTask(
			ctx,
			ic,
			bc,
			sharedEnv,
			dutName,
			hive,
			options,
			sessionTag,
		)
		if err != nil {
			fmt.Fprintf(a.GetErr(), "%s: %s\n", dutName, err.Error())
		} else {
			fmt.Fprintf(a.GetOut(), "%s: %s\n", dutName, url)
		}
	}

	utils.PrintTasksBatchLink(a.GetOut(), e.SwarmingService, sessionTag)
	return nil
}

func (c *repairDutsAdminLib) getBuilderAndTaskName() (string, string) {
	builderName := c.bbBuilder
	if c.onlyVerify {
		builderName = "verify"
	}
	taskName := string(buildbucket.Recovery)
	if c.deepRepair {
		taskName = string(buildbucket.DeepRecovery)
	}
	return builderName, taskName
}
