// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	b64 "encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/cros/recovery/config"
	"infra/libs/skylab/buildbucket"
	"infra/libs/skylab/common/heuristics"
)

// UpdateCellularLabels queries and updates the cellular-related static labels on the DUT.
// This task is not included as part of the automatic repair as we generally only want to
// run it when first deploying the DUT or when updating cellular peripherals in the testbed.
var UpdateCellularLabels = &subcommands.Command{
	UsageLine: "update-cellular",
	ShortDesc: "Query and update cellular-related deployment labels.",
	CommandRun: func() subcommands.CommandRun {
		c := &cellularUpdateCommandRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		return c
	},
}

type cellularUpdateCommandRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags
}

func (command *cellularUpdateCommandRun) Run(app subcommands.Application, args []string, env subcommands.Env) int {
	if err := command.innerRun(app, args, env); err != nil {
		cmdlib.PrintError(app, err)
		return 1
	}
	return 0
}

func (command *cellularUpdateCommandRun) innerRun(app subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) == 0 {
		return errors.Reason("update cellular labels: no host name specified").Err()
	}
	ctx := cli.GetContext(app, command, env)
	httpClient, err := buildbucket.NewHTTPClient(ctx, &command.authFlags)
	if err != nil {
		return errors.Annotate(err, "update cellular labels").Err()
	}
	buildBucketClient, err := buildbucket.NewClient(ctx, httpClient, site.DefaultPRPCOptions)
	if err != nil {
		return errors.Annotate(err, "update cellular labels").Err()
	}
	plan, err := json.Marshal(config.UpdateCellularConfig())
	if err != nil {
		return errors.Reason("update cellular labels: failed to create JSON config: %v", err).Err()
	}
	configuration := b64.StdEncoding.EncodeToString(plan)
	for _, hostName := range args {
		hostName = heuristics.NormalizeBotNameToDeviceName(hostName)
		commandEnv := command.envFlags.Env()
		url, _, err := buildbucket.ScheduleTask(
			ctx,
			buildBucketClient,
			buildbucket.CIPDLatest,
			&buildbucket.Params{
				UnitName:         hostName,
				TaskName:         string(buildbucket.Custom),
				AdminService:     commandEnv.AdminService,
				InventoryService: commandEnv.UFSService,
				Configuration:    configuration,
				UpdateInventory:  true,
				ExtraTags: []string{
					"task:update_cellular",
					site.ClientTag,
					fmt.Sprintf("Buildbucket version: %s", buildbucket.CIPDLatest),
				},
			},
			"mallet",
		)
		if err != nil {
			fmt.Fprintf(app.GetErr(), "Failed to create task for %q: %s\n", hostName, err)
		} else {
			fmt.Fprintf(app.GetOut(), "Sucessfully created task for %q: %s\n", hostName, url)
		}
	}
	return nil
}
