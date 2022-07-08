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
	}
	// Servo plan is not critical we just care to start servod.
	rc.Plans[PlanServo].AllowFail = true
	// Remove closing plan as we do not collect any logs or update states kin spacial ways.
	delete(rc.Plans, PlanClosing)
	cp := rc.Plans[PlanCrOS]
	const targetAction = "Download stable image to USB-key"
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

// DeepRepairConfig creates configuration to perform deep repair.
//
// Please look to the configuration to see all steps.
// Configuration is not critical and do not update the state of the DUT.
// Please do not apply close plan from repair to avoid unexpected state changes.
func DeepRepairConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanServo,
			PlanCrOS,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanCrOS: {
				CriticalActions: []string{
					"Flash EC (FW) by servo",
					"Flash AP (FW) and set GBB to 0x18 from fw-image by servo (without reboot)",
					"Download stable image to USB-key",
					"Install OS in DEV mode by USB-drive",
				},
				Actions: crosRepairActions(),
			},
			PlanServo: {
				CriticalActions: []string{
					"Set state:MISSING_CONFIG",
					"Servo is know in the setup",
					"Set state:WRONG_CONFIG",
					"Servod port specified",
					"Servo serial is specified",
					"Set state:SERVO_HOST_ISSUE",
					"Initialize docker container",
					"Set state:NO_SSH",
					"Device is pingable",
					"Device is SSHable",
					"Servo_v3 uptime is not long",
					"servo_power_cycle_root_servo",
					"Set state:SERVO_HOST_ISSUE",
					"Mark labstation as servod is in-use",
					"Set state:BROKEN",
					"Has enough free disk space",
					"Cache latest servod start time",
					"Set state:NOT_CONNECTED",
					"Servo_v4(p1) main present",
					"Set state:NEED_REPLACEMENT",
					"Servo_v3 root present",
					"Set state:SERVO_UPDATER_ISSUE",
					"All servo's fw updated",
					"Set state:SERVO_HOST_ISSUE",
					"Start servod daemon without recovery",
					"Servod is responsive to dut-control",
				},
				Actions: servoActions(),
			},
			PlanClosing: {
				CriticalActions: []string{
					"Remove in-use flag on servo-host",
					"Stop servod",
				},
				Actions: crosCloseActions(),
			},
		},
	}
}
