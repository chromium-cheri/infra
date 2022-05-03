// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/shivas/site"
	"infra/cros/recovery/tasknames"
	"infra/cmd/shivas/utils"
	"infra/libs/skylab/buildbucket"
	"infra/libs/skylab/buildbucket/labpack"
	"infra/libs/skylab/worker"
	"infra/libs/swarming"
)

const dayInMinutes = 24 * 60

type auditRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	expirationMins           int
	runVerifyServoUSB        bool
	runVerifyDUTStorage      bool
	runVerifyServoFw         bool
	runFlashServoKeyboardMap bool
	runVerifyDutMacaddr      bool
	runVerifyRpmConfig       bool

	actions string
	paris   bool
}

// AuditDutsCmd contains audit-duts command specification
var AuditDutsCmd = &subcommands.Command{
	UsageLine: "audit-duts",
	ShortDesc: "Audit the DUT by name",
	LongDesc: `Audit the DUT by name.
	./shivas audit-duts -action1 -action2 <dut_name1> ...
	Schedule a swarming Audit task with required actions to the DUT to verify it.`,
	CommandRun: func() subcommands.CommandRun {
		c := &auditRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.runVerifyServoUSB, "servo-usb", false, "Run the verifier for Servo USB drive.")
		c.Flags.BoolVar(&c.runVerifyDUTStorage, "dut-storage", false, "Run the verifier for DUT storage.")
		c.Flags.BoolVar(&c.runVerifyServoFw, "servo-fw", false, "Run the verifier for Servo firmware update.")
		c.Flags.BoolVar(&c.runFlashServoKeyboardMap, "servo-keyboard", false, "Run the action to flash Servo keyboard map to the DUT.")
		c.Flags.BoolVar(&c.runVerifyDutMacaddr, "dut-macaddr", false, "Run the verifier to check and cache mac address of DUT NIC to Servo.")
		c.Flags.BoolVar(&c.runVerifyRpmConfig, "rpm-config", false, "Run the verifier to check and cache mac address of DUT NIC to Servo.")
		c.Flags.IntVar(&c.expirationMins, "expiration-mins", 10, "The expiration minutes of the task request.")
		c.Flags.BoolVar(&c.paris, "paris", false, "Use PARIS rather than legacy flow (dogfood).")
		return c
	},
}

// Run represent runner for reserve command
func (c *auditRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// innerRunWithParis runs audit for a paris task.
// We assume that the input parameters have been validated.
//
// Keep the behavior of this function consistent with innerRun.
func (c *auditRun) innerRunWithParis(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	e := c.envFlags.Env()
	creator, err := swarming.NewTaskCreator(ctx, &c.authFlags, e.SwarmingService)
	bc, err := buildbucket.NewClient(ctx, c.authFlags, site.DefaultPRPCOptions, "chromeos", "labpack", "labpack")
	if err != nil {
		return errors.Annotate(err, "paris").Err()
	}
	successMap := make(map[string]*swarming.TaskInfo)
	errorMap := make(map[string]error)
	sessionTag := fmt.Sprintf("admin-session:%s", uuid.New().String())
	for _, host := range args {
		creator.GenerateLogdogTaskCode()

		cmd := &worker.Command{TaskName: "audit"}
		cmd.LogDogAnnotationURL = creator.LogdogURL()
		taskInfo, err := scheduleAuditBuilder(ctx, bc, e, host, sessionTag)
		if err != nil {
			errorMap[host] = err
		} else {
			successMap[host] = taskInfo
		}
	}
	utils.PrintTasksBatchLink(a.GetOut(), e.SwarmingService, sessionTag)
	return nil
}

// innerRun is the main entrypoint for audit duts.
//
// Keep the behavior of this function consistent with innerRunWithParis.
func (c *auditRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) (err error) {
	ctx := cli.GetContext(a, c, env)
	err = c.validateArgs(args)
	if err != nil {
		return errors.Annotate(err, "audit dut").Err()
	}
	if c.paris {
		return errors.Annotate(c.innerRunWithParis(ctx, a, args, env), "audit dut").Err()
	}
	e := c.envFlags.Env()
	creator, err := swarming.NewTaskCreator(ctx, &c.authFlags, e.SwarmingService)
	if err != nil {
		return errors.Annotate(err, "audit dut").Err()
	}
	creator.LogdogService = e.LogdogService
	successMap := make(map[string]*swarming.TaskInfo)
	errorMap := make(map[string]error)
	for _, host := range args {
		cmd := &worker.Command{
			TaskName: "admin_audit",
			Actions:  c.actions,
		}
		creator.GenerateLogdogTaskCode()
		cmd.LogDogAnnotationURL = creator.LogdogURL()
		task, err := creator.LegacyAuditTask(ctx, e.SwarmingServiceAccount, host, c.expirationMins*60, cmd.Args(), cmd.LogDogAnnotationURL)
		if err != nil {
			errorMap[host] = err
		} else {
			successMap[host] = task
		}
	}
	creator.PrintResults(a.GetOut(), successMap, errorMap)
	return nil
}

func (c *auditRun) validateArgs(args []string) (err error) {
	if c.expirationMins >= dayInMinutes {
		return errors.Reason("validate args: expiration minutes (%d minutes) cannot exceed 1 day [%d minutes]", c.expirationMins, dayInMinutes).Err()
	}
	if len(args) == 0 {
		return errors.Reason("validate args: at least one host has to provided").Err()
	}
	c.actions, err = c.collectActions()
	if err != nil {
		return errors.Annotate(err, "validate args").Err()
	}
	return nil
}

// collectActions presents logic to generate actions string to run audit task.
//
// At least one action has to be specified.
func (c *auditRun) collectActions() (string, error) {
	var a []string
	if c.runVerifyDUTStorage {
		a = append(a, "verify-dut-storage")
	}
	if c.runVerifyServoUSB {
		a = append(a, "verify-servo-usb-drive")
	}
	if c.runVerifyServoFw {
		a = append(a, "verify-servo-fw")
	}
	if c.runFlashServoKeyboardMap {
		a = append(a, "flash-servo-keyboard-map")
	}
	if c.runVerifyDutMacaddr {
		a = append(a, "verify-dut-macaddr")
	}
	if c.runVerifyRpmConfig {
		a = append(a, "verify-rpm-config")
	}
	if len(a) == 0 {
		return "", errors.Reason("collect actions: no actions was specified to run").Err()
	}
	return strings.Join(a, ","), nil
}

// scheduleAuditBuilder schedules a labpack Buildbucket builder/recipe with the necessary arguments to run repair.
func scheduleAuditBuilder(ctx context.Context, bc buildbucket.Client, e site.Environment, host string, adminSession string) (*swarming.TaskInfo, error) {
	v := labpack.CIPDProd
	p := &labpack.Params{
		UnitName:       host,
		TaskName:       string(tasknames.Audit),
		AuditTasks:     c.actions,
		EnableRecovery: false,
		AdminService:   e.AdminService,
		// Note: UFS service is inventory service for fleet.
		InventoryService: e.UnifiedFleetService,
		NoStepper:        false,
		NoMetrics:        false,
		UpdateInventory:  true,
		// Note: Scheduled tasks are not expected custom configuration.
		Configuration: "",
		ExtraTags: []string{
			adminSession,
			"task:audit",
			parisClientTag,
			fmt.Sprintf("version:%s", v),
		},
	}
	taskID, err := labpack.ScheduleTask(ctx, bc, v, p)
	if err != nil {
		return nil, err
	}
	taskInfo := &swarming.TaskInfo{
		// Use an ID format that makes it extremely obvious that we're dealing with a
		// buildbucket invocation number rather than a swarming task.
		ID:      fmt.Sprintf("buildbucket:%d", taskID),
		TaskURL: bc.BuildURL(taskID),
	}
	return taskInfo, nil
}
