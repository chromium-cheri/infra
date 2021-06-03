// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"context"
	"fmt"
	"os"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/grpc/metadata"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	commonFlags "infra/cmd/mallet/internal/cmd/cmdlib"
	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/cros/recovery"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// LocalRepair subcommand: Running repair against the DUT from local environment.
var LocalRepair = &subcommands.Command{
	UsageLine: "local-repair",
	ShortDesc: "Run repair from local env.",
	LongDesc: `Run repair against a DUT from local environment.

For local testing you can set hostname to local env RECOVERY_UNIT and then it will picked up from it instead provide every time.`,
	CommandRun: func() subcommands.CommandRun {
		c := &localRepairRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.CommonFlags.Register(&c.Flags)
		c.envFlags.Register(&c.Flags)
		return c
	},
}

type localRepairRun struct {
	subcommands.CommandRunBase
	commonFlags.CommonFlags
	authFlags authcli.Flags
	envFlags  site.EnvFlags
}

func (c *localRepairRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *localRepairRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	var unit string
	if len(args) > 1 {
		return errors.New("Does not support more than one unit per request")
	} else if len(args) == 1 {
		unit = args[0]
	} else {
		// For local testing unit can provided by RECOVERY_UNIT.
		unit = os.Getenv("RECOVERY_UNIT")
	}
	if unit == "" {
		return errors.New("Repair target is not specified")
	}

	ctx := cli.GetContext(a, c, env)
	ctx = setupContextNamespace(ctx, ufsUtil.OSNamespace)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	if c.Verbose() {
		fmt.Fprintf(a.GetErr(), "Init TLW with inventory: %s and csa: %s sources\n", e.UFSService, e.AdminService)
	}
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UFSService,
		Options: site.UFSPRPCOptions,
	})
	csa := fleet.NewInventoryPRPCClient(
		&prpc.Client{
			C:       hc,
			Host:    e.AdminService,
			Options: site.DefaultPRPCOptions,
		},
	)
	inArgs := &recovery.InputArgs{
		TaskName: recovery.TaskTypeRepair,
		Unit:     unit,
	}
	tlw, err := recovery.NewLocalTLW(ic, csa)
	if err != nil {
		return errors.Annotate(err, "Local repair").Err()
	}
	defer tlw.Close()
	if err = recovery.Run(ctx, inArgs, tlw); err != nil {
		return errors.Annotate(err, "Local repair").Err()
	}
	fmt.Fprintf(a.GetOut(), "Task: %s on %s has completed successfully\n", inArgs.TaskName, unit)
	return nil
}

func setupContextNamespace(ctx context.Context, namespace string) context.Context {
	md := metadata.Pairs(ufsUtil.Namespace, namespace)
	return metadata.NewOutgoingContext(ctx, md)
}
