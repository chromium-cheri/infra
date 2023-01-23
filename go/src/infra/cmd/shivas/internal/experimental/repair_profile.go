// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package experimental

import (
	"fmt"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"
	"github.com/maruel/subcommands"
	"google.golang.org/api/iterator"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"

	"infra/cmd/shivas/site"
)

// AuditDutsCmd contains audit-duts command specification
var RepairProfileCmd = &subcommands.Command{
	UsageLine: "get-repair-profile",
	ShortDesc: "get repair profile for a particular host in past 3 months",
	LongDesc: `get repair profile for a particular host in past 3 months.
	./shivas get-repair-profile -hostname ...`,
	CommandRun: func() subcommands.CommandRun {
		c := &repairProfileRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.hostname, "hostname", "", "a hostname to query")
		return c
	},
}

type repairProfileRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	hostname string
}

func (c *repairProfileRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

func (c *repairProfileRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) (err error) {
	ctx := cli.GetContext(a, c, env)

	if len(c.hostname) == 0 {
		return fmt.Errorf("Must specify a hostname to query")
	}

	client, err := bigquery.NewClient(ctx, "unified-fleet-system")
	if err != nil {
		return err
	}
	q := client.Query(`select bot_id, end_time, servo_state, servo_usb_state, pool, last_task_id as failed_test_taskid, task_id as auto_repair_taskid from ` +
		"`chrome-fleet-analytics.cros_fleet.repair_jobs_in_past_180days` " +
		`where bot_id=` + fmt.Sprintf("%q", c.hostname) +
		` and last_dut_state="ready" and initial_dut_state="needs_repair" and next_dut_state="repair_failed"
	order by end_time desc limit 3
	`)
	it, err := q.Read(ctx)
	if err != nil {
		fmt.Println(q)
		return err
	}

	type repairInfo struct {
		Bot_id             string
		End_time           civil.DateTime
		Servo_state        string
		Servo_usb_state    string
		Pool               string
		Failed_test_taskid string
		Auto_repair_taskid string
	}

	var repairProfiles []*RepairProfile
	pacific, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		return err
	}
	for {
		var c repairInfo
		err := it.Next(&c)
		if err == iterator.Done {
			break
		}
		if err != nil {
			fmt.Println("Fail to read")
			fmt.Println(err)
		}
		fmt.Println(c.Bot_id, c.End_time)
		repairProfiles = append(repairProfiles, &RepairProfile{
			botId: c.Bot_id,
			time:  c.End_time.In(pacific).Format("2006-01-02 15:04:05"),
			firstAutoRepairTask: &Job{
				taskID:        c.Auto_repair_taskid,
				servoState:    c.Servo_state,
				servoUSBState: c.Servo_usb_state,
				pool:          c.Pool,
			},
			failedTaskID: c.Failed_test_taskid,
		})
	}

	type tmp struct {
		Bot_id             string
		End_time           civil.DateTime
		Auto_repair_taskid string
		Initial_dut_state  string
		Next_dut_state     string
		Servo_state        string
		Servo_usb_state    string
		Pool               string
	}
	for _, rp := range repairProfiles {
		q = client.Query(`select bot_id, end_time, task_id as auto_repair_taskid, initial_dut_state, next_dut_state, servo_state, servo_usb_state, pool from ` +
			"`chrome-fleet-analytics.cros_fleet.repair_jobs_in_past_180days` " +
			`where bot_id=` + fmt.Sprintf("%q", c.hostname) +
			` and end_time > ` + fmt.Sprintf("%q", rp.time) +
			` order by end_time limit 51
	`)
		fmt.Println(q)
		it2, err := q.Read(ctx)
		if err != nil {
			fmt.Println(q)
			return err
		}
		for {
			var c tmp
			err := it2.Next(&c)
			if err == iterator.Done {
				break
			}
			if err != nil {
				fmt.Println("Fail to read")
				fmt.Println(err)
			}
			if c.Auto_repair_taskid != rp.firstAutoRepairTask.taskID {
				rp.retryTimes++
				rp.FollowedAutoRepairTasks = append(rp.FollowedAutoRepairTasks, &Job{
					taskID:        c.Auto_repair_taskid,
					servoState:    c.Servo_state,
					servoUSBState: c.Servo_usb_state,
					pool:          c.Pool,
				})
			}
			if c.Next_dut_state == "ready" {
				break
			}
			if c.Next_dut_state == "needs_manual_repair" {
				rp.needsManualRepair = true
				break
			}
		}
	}

	fmt.Printf("\nHost %s\n", c.hostname)
	for i, rp := range repairProfiles {
		fmt.Printf("The %dth failed auto-repair:\n", i)
		fmt.Printf("	Caused by task %s\n (around %s)", rp.failedTaskID, rp.time)
		fmt.Printf("	Failed first auto-repair: %s (servo_state:%s, servo_usb_state:%s, pool:%s)\n", rp.firstAutoRepairTask.taskID, rp.firstAutoRepairTask.servoState, rp.firstAutoRepairTask.servoUSBState, rp.firstAutoRepairTask.pool)
		fmt.Printf("	Failed follow-up auto-repairs:\n")
		for _, t := range rp.FollowedAutoRepairTasks {
			fmt.Printf("		%s (servo_state:%s, servo_usb_state:%s, pool:%s)\n", t.taskID, t.servoState, t.servoUSBState, t.pool)
		}
		fmt.Printf("	Retried %d times\n", rp.retryTimes)
		fmt.Printf("	Enter needs_manual_repair? %t\n", rp.needsManualRepair)
		fmt.Println()
	}
	return nil
}

type RepairProfile struct {
	botId                   string
	time                    string
	failedTaskID            string
	firstAutoRepairTask     *Job
	FollowedAutoRepairTasks []*Job
	retryTimes              int
	needsManualRepair       bool
}

type Job struct {
	taskID        string
	approxTime    string
	servoState    string
	servoUSBState string
	pool          string
}
