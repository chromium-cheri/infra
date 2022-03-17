// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	b64 "encoding/base64"
	"encoding/json"
	"fmt"
	"log"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/cros/recovery/config"
	"infra/cros/recovery/tasknames"
	"infra/libs/skylab/buildbucket"
	"infra/libs/skylab/buildbucket/labpack"
)

// Recovery subcommand: Recovering the devices.
var DownloadToUsbDrive = &subcommands.Command{
	UsageLine: "usb-download",
	ShortDesc: "Download image to servo USB-drive.",
	LongDesc:  "Download image to servo USB-drive.",
	CommandRun: func() subcommands.CommandRun {
		c := &downloadToUsbDriveRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.osName, "image", "", "ChromeOS version name like eve-release/R86-13380.0.0")
		c.Flags.StringVar(&c.osPath, "gs-path", "", "GS path to where the payloads are located. Example: gs://chromeos-image-archive/eve-release/R86-13380.0.0")
		return c
	},
}

type downloadToUsbDriveRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	osName string
	osPath string
}

func (c *downloadToUsbDriveRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *downloadToUsbDriveRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	hc, err := buildbucket.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "custom provision run").Err()
	}
	bc, err := buildbucket.NewClient2(ctx, hc, site.DefaultPRPCOptions, site.BBProject, site.MalletBucket, site.MalletBuilder)
	if err != nil {
		return errors.Annotate(err, "custom provision run").Err()
	}
	if len(args) == 0 {
		return errors.Reason("create recovery task: unit is not specified").Err()
	}
	unit := args[0]
	e := c.envFlags.Env()
	configuration := b64.StdEncoding.EncodeToString(c.createPlan())
	taskID, err := labpack.ScheduleTask(
		ctx,
		bc,
		&labpack.Params{
			UnitName:         unit,
			TaskName:         string(tasknames.Custom),
			AdminService:     e.AdminService,
			InventoryService: e.UFSService,
			NoMetrics:        true,
			Configuration:    configuration,
		},
	)
	if err != nil {
		return errors.Annotate(err, "create recovery task").Err()
	}
	fmt.Fprintf(a.GetOut(), "Created recovery task for %s: %s\n", unit, bc.BuildURL(taskID))
	return nil
}

func (c *downloadToUsbDriveRun) createPlan() []byte {
	rc := config.CrosRepairConfig()
	rc.PlanNames = []string{
		config.PlanServo,
		config.PlanCrOS,
		config.PlanClosing,
	}
	rc.Plans[config.PlanServo].AllowFail = false
	cp := rc.Plans[config.PlanCrOS]
	targetAction := "Download stable image to USB-key"
	cp.CriticalActions = []string{targetAction}
	var newArgs []string
	if c.osPath != "" {
		newArgs = append(newArgs, fmt.Sprintf("os_image_path:%s", c.osPath))
	} else if c.osName != "" {
		newArgs = append(newArgs, fmt.Sprintf("os_name:%s", c.osName))
	}
	cp.GetActions()[targetAction].ExecExtraArgs = newArgs
	return mustCreateConfigJSON(rc)
}

func mustCreateConfigJSON(c *config.Configuration) []byte {
	b, err := json.Marshal(c)
	if err != nil {
		log.Fatalf("Failed to create JSON config: %v", err)
	}
	return b
}
