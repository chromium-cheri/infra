// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"fmt"
	"os"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/cros/recovery"
	"infra/cros/recovery/customtlw"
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
	var targetUnit string
	if len(args) > 0 {
		targetUnit = args[0]
	} else {
		// For local testing you can set TARGET_UNIT and then we do not need provide it every time.
		targetUnit = os.Getenv("TARGET_UNIT")
	}
	if targetUnit == "" {
		return errors.New("Repair target is not specified")
	}

	ctx := cli.GetContext(a, c, env)
	inArgs := &recovery.InputArgs{
		TaskName:   recovery.TaskTypeRepair,
		TargetUnit: targetUnit,
	}
	e := c.envFlags.Env()
	tlw := customtlw.NewTlw(e.UFSService, e.AdminService)
	fmt.Fprintf(a.GetOut(), "Init TLW with inventory: %s and stable-version: %s sources\n", e.UFSService, e.AdminService)
	r, err := recovery.NewRecovery(ctx, inArgs, tlw)
	if err != nil {
		return errors.Annotate(err, "Create recovery instance").Err()
	}
	fmt.Fprintf(a.GetOut(), "Created new recovery instance for input: %s\n", inArgs)
	err = r.Run(ctx)
	if err != nil {
		return errors.Annotate(err, "Run recovery instance").Err()
	}
	fmt.Fprintf(a.GetOut(), "Success full finished run task %s: %s\n", inArgs.TaskName, targetUnit)
	return nil
}
