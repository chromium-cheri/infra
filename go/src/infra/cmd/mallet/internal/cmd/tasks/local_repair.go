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
	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/cros/recovery"
	"infra/cros/recovery/customtlw"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// LocalRepair subcommand: Running repair against the DUT from local environment.
var LocalRepair = &subcommands.Command{
	UsageLine: "local-repair",
	ShortDesc: "Run repair from local",
	LongDesc:  "Running repair against the DUT from local environment.",
	CommandRun: func() subcommands.CommandRun {
		c := &localRepairRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		return c
	},
}

type localRepairRun struct {
	subcommands.CommandRunBase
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
	if len(args) > 0 {
		unit = args[0]
	} else {
		// For local testing you can set RECOVERY_UNIT and then we do not need provide it every time.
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
	fmt.Fprintf(a.GetOut(), "Init TLW with inventory: %s and csa: %s sources\n", e.UFSService, e.AdminService)
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UFSService,
		Options: site.DefaultPRPCOptions,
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
	tlw := customtlw.NewTlw(ic, csa)
	r, err := recovery.NewRecovery(ctx, inArgs, tlw)
	if err != nil {
		return errors.Annotate(err, "Create recovery instance").Err()
	}
	fmt.Fprintf(a.GetOut(), "Created new recovery instance for input: %s\n", inArgs)
	err = r.Run(ctx)
	if err != nil {
		return errors.Annotate(err, "Run recovery instance").Err()
	}
	fmt.Fprintf(a.GetOut(), "Success full finished run task %s: %s\n", inArgs.TaskName, unit)
	return nil
}

func setupContextNamespace(ctx context.Context, namespace string) context.Context {
	md := metadata.Pairs(ufsUtil.Namespace, namespace)
	return metadata.NewOutgoingContext(ctx, md)
}
