// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"fmt"
)

// DownloadImageToServoUSBDrive creates configuration to download image to USB-drive connected to the servo.
func DownloadImageToServoUSBDrive(gsImagePath, imageName string) *Configuration {
	rc := CrosRepairConfig()
	rc.PlanNames = []string{
		PlanServo,
		PlanCrOS,
		PlanClosing,
	}
	rc.Plans[PlanServo].AllowFail = false
	cp := rc.Plans[PlanCrOS]
	targetAction := "Download stable image to USB-key"
	cp.CriticalActions = []string{targetAction}
	var newArgs []string
	if gsImagePath != "" {
		newArgs = append(newArgs, fmt.Sprintf("os_image_path:%s", gsImagePath))
	} else if imageName != "" {
		newArgs = append(newArgs, fmt.Sprintf("os_name:%s", imageName))
	}
	cp.GetActions()[targetAction].ExecExtraArgs = newArgs
	return rc
}

// ReserveDutConfig creates configuration to reserve a dut
func ReserveDutConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanCrOS,
		},
		Plans: map[string]*Plan{
			PlanCrOS: {
				CriticalActions: []string{
					"dut_state_reserved",
				},
			},
		},
	}
}

// ReserveDutTimedConfig create configuration to reserve a dut with time limit
func ReserveDutTimedConfig(reserveTimeInMinute int) *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanCrOS,
		},
		Plans: map[string]*Plan{
			PlanCrOS: {
				CriticalActions: []string{
					"dut_state_needs_repair",
					"sleep until time expired",
				},
				Actions: map[string]*Action{
					"sleep until time expired": {
						Docs: []string{
							"sleep until time expired",
						},
						ExecName: "cros_run_shell_command",
						ExecExtraArgs: []string{
							fmt.Sprintf("sleep %d", reserveTimeInMinute*60),
						},
					},
				},
			},
		},
	}
}
