// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	b64 "encoding/base64"
	"fmt"
	"os"

	"github.com/google/uuid"
	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/libs/fleet/device"
	"infra/libs/fleet/scheduling"
	schedulingapi "infra/libs/fleet/scheduling/api"
	"infra/libs/skylab/buildbucket"
	"infra/libs/skylab/common/heuristics"
	"infra/libs/skylab/swarming"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
)

// Recovery subcommand: recover the devices.
var Recovery = &subcommands.Command{
	UsageLine: "recovery",
	ShortDesc: "Recovery the DUT",
	LongDesc:  "Recovery the DUT.",
	CommandRun: func() subcommands.CommandRun {
		c := &recoveryRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.onlyVerify, "only-verify", false, "Block recovery actions and run only verifiers.")
		c.Flags.StringVar(&c.configFile, "config", "", "Path to the custom json config file.")
		c.Flags.BoolVar(&c.noStepper, "no-stepper", false, "Block steper from using. This will prevent by using steps and you can only see logs.")
		c.Flags.BoolVar(&c.useCsa, "use-csa", true, "Use CSA Service or not.")
		c.Flags.BoolVar(&c.deployTask, "deploy", false, "Run deploy task. By default run recovery task.")
		c.Flags.BoolVar(&c.updateUFS, "update-ufs", false, "Update result to UFS. By default no.")
		c.Flags.BoolVar(&c.latest, "latest", false, "Use latest version of CIPD when scheduling. By default no.")
		c.Flags.StringVar(&c.adminSession, "admin-session", "", "Admin session used to group created tasks. By default generated.")
		return c
	},
}

type recoveryRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	onlyVerify   bool
	noStepper    bool
	useCsa       bool
	configFile   string
	deployTask   bool
	updateUFS    bool
	latest       bool
	adminSession string
}

func (c *recoveryRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *recoveryRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	hc, err := buildbucket.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "recovery run").Err()
	}
	bc, err := buildbucket.NewClient(ctx, hc, site.DefaultPRPCOptions)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return errors.Reason("create recovery task: unit is not specified").Err()
	}
	// Admin session used to created common tag across created tasks.
	if c.adminSession == "" {
		c.adminSession = uuid.New().String()
	}
	sessionTag := fmt.Sprintf("admin-session:%s", c.adminSession)
	e := c.envFlags.Env()

	// Instantiate task scheduling API
	authOpts, err := c.authFlags.Options()
	if err != nil {
		return err
	}
	schedukeAPI, err := scheduling.NewTaskSchedulingAPI(ctx, scheduling.SchedukeProviderID, e.TaskSchedulingEnv, authOpts)
	if err != nil {
		return err
	}

	// Instantiate UFS client
	ufsClient := ufsapi.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UFSService,
		Options: site.DefaultPRPCOptions,
	})

	for _, unit := range args {
		unit = heuristics.NormalizeBotNameToDeviceName(unit)
		var configuration string
		if c.configFile != "" {
			b, err := os.ReadFile(c.configFile)
			if err != nil {
				return errors.Annotate(err, "create recovery task: open configuration file").Err()
			}
			configuration = b64.StdEncoding.EncodeToString(b)
		}
		task := string(buildbucket.Recovery)
		if c.deployTask {
			task = string(buildbucket.Deploy)
		}

		v := buildbucket.CIPDProd
		if c.latest {
			v = buildbucket.CIPDLatest
		}
		var csaAddr string
		if c.useCsa {
			csaAddr = e.AdminService
		}

		// Assume pool is first in list.
		pools, err := device.GetPools(ctx, ufsClient, unit)
		if err != nil {
			fmt.Fprintf(a.GetOut(), "Could not get pools for %s\n", unit)
		}

		bbParams := &buildbucket.Params{
			UnitName:         unit,
			TaskName:         task,
			EnableRecovery:   !c.onlyVerify,
			AdminService:     csaAddr,
			InventoryService: e.UFSService,
			UpdateInventory:  c.updateUFS,
			NoStepper:        c.noStepper,
			NoMetrics:        false,
			Configuration:    configuration,
			ExtraTags: []string{
				sessionTag,
				fmt.Sprintf("task:%s", task),
				site.ClientTag,
				fmt.Sprintf("version:%s", v),
				"qs_account:unmanaged_p0",
			},
		}

		schedukeAPIConfig := &schedulingapi.Config{}
		shouldUseDM := false
		if len(pools) > 0 {
			schedukeAPIConfig = &schedulingapi.Config{
				Backend: &schedulingapi.Config_SchedukeBackend_{
					SchedukeBackend: &schedulingapi.Config_SchedukeBackend{
						Pool: pools[0],
					},
				},
			}
			shouldUseDM, err = schedukeAPI.ShouldUseDM(
				ctx,
				&schedulingapi.ShouldUseDMRequest{
					Config: schedukeAPIConfig,
				},
			)
			if err != nil {
				fmt.Fprintf(a.GetOut(), "Could not check if should use DM: %s\n", err)
			}
		}

		if shouldUseDM {
			bbReq, err := buildbucket.ConstructBBRequest(ctx, bbParams, "mallet", v)
			_, err = schedukeAPI.ScheduleTask(
				ctx,
				&schedulingapi.ScheduleTaskRequest{
					Config:             schedukeAPIConfig,
					BuildbucketRequest: bbReq,
					DeviceName:         unit,
				},
			)
			if err != nil {
				return errors.Annotate(err, "schedule recovery with Scheduke").Err()
			}
		} else {
			url, _, err := buildbucket.ScheduleTask(ctx, bc, v, bbParams, "mallet")
			if err != nil {
				return errors.Annotate(err, "create recovery task").Err()
			}
			fmt.Fprintf(a.GetOut(), "Created recovery task for %s: %s\n", unit, url)
		}
	}
	fmt.Fprintf(a.GetOut(), "Created tasks: %s\n", swarming.TaskListURLForTags(e.SwarmingService, []string{sessionTag}))
	return nil
}
