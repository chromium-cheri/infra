// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/servo/topology"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/internal/retry"
	"infra/cros/recovery/tlw"
)

const (
	// This is the command to get servo firmware version for requested
	// board and channel.
	latestVersionCMD = "servo_updater -p -b %q -c %s | grep firmware"

	// This character separates out the fields from the output of
	// servo updater command line utility. For example, an output is
	// "firmware: servo_v4_v2.4.58-c37246f9c". The splitter is
	// required to separate out the string after ':'.
	servoUpdaterOutputSplitter = ":"

	// // This command fetches the path to the latest available firmware
	// // on host.
	// latestFirmwareVersionCMD = "realpath /usr/share/servo_updater/firmware/%s.bin"

	// Commands to update FW for servo. Always reboot servo after update.
	fwUpdateCmdTail         = `-b %s -s %s -c %s --reboot`
	fwUpdateCmd             = `servo_updater ` + fwUpdateCmdTail
	fwUpdateForContainerCmd = `python /update_servo_firmware.py ` + fwUpdateCmdTail
	fwUpdateForceCmdTail    = ` --force `

	// fwUpdaterTimeout is the max time it allows for the firmware update command to execute before fail.
	fwUpdaterTimeout = 120 * time.Second

	// killActiveUpdaterProcessesTimeout is the max time it allows for the killing firmware active update process to execute before fail.
	killActiveUpdaterProcessesTimeout = 30 * time.Second

	// Commands to kill active servo_updater
	findActiveUpdatersCoreCmd = `ps aux | grep -ie [s]ervo_updater |grep "%s" `
	printActiveUpdatersIDsCmd = findActiveUpdatersCoreCmd + `| awk '{print $2}' `
	killActiveUpdatersCmd     = printActiveUpdatersIDsCmd + `| xargs kill -9 `
)

var (
	// supported_servo_firmware_map is the map for all the supported servo devices that are capable of updating its servo firmware.
	supported_servo_firmware_map = map[string]bool{
		topology.SERVO_V4_TYPE:          true,
		topology.SERVO_V4P1_TYPE:        true,
		topology.SERVO_SERVO_MICRO_TYPE: true,
		topology.SERVO_C2D2_TYPE:        true,
		topology.SERVO_SWEETBERRY_TYPE:  true,
	}
	// servoUpdateIssueMessages is the list of known, tracking issue related to servo_updater.
	servoUpdateIssueMessages = []string{"Configuration not set"}
)

// Checks whether the servo update is required for the passed servo device.
func needsUpdate(ctx context.Context, runner execs.Runner, device *tlw.ServoTopologyItem, channel tlw.ServoFirmwareChannel) bool {
	if !supported_servo_firmware_map[device.Type] {
		log.Debug(ctx, "Needs Update: servo type %q cannot be updated", device.Type)
		return false
	}
	if isVersionOutdated(ctx, runner, device, channel) {
		log.Debug(ctx, "Needs Update: version is outdated, update needed.")
		return true
	}
	log.Debug(ctx, "Needs Update: Device Type is %q, update not needed.", device.Type)
	return false
}

// Checks whether the servo version is outdated for the passed servo device.
func isVersionOutdated(ctx context.Context, runner execs.Runner, device *tlw.ServoTopologyItem, channel tlw.ServoFirmwareChannel) bool {
	cVersion := device.FwVersion
	log.Debug(ctx, "Is Version Outdated: current version is %q", cVersion)
	if cVersion == "" {
		return true
	}
	lVersion := latestVersionFromUpdater(ctx, runner, channel, device.Type)

	log.Debug(ctx, "Is Version Outdated: latest version is %q", lVersion)
	// In LABPACK, if lVersion is empty, we raise an
	// exception. However, we really only care whether latest version
	// is available (i.e. is non-empty string), so that we can compare
	// it with current version.
	return cVersion != lVersion
}

// Get latest available version from the servo_updater command.
func latestVersionFromUpdater(ctx context.Context, runner execs.Runner, channel tlw.ServoFirmwareChannel, board string) string {
	result, err := runner(ctx, fmt.Sprintf(latestVersionCMD, board, strings.ToLower(string(channel))))
	// An example result is "firmware: servo_v4_v2.4.58-c37246f9c". We
	// need to parse-out the string after ":" here, because that is
	// the firmware version value we are looking for.
	if err == nil {
		resultComponents := strings.Split(result, servoUpdaterOutputSplitter)
		if len(resultComponents) == 2 {
			return strings.TrimSpace(resultComponents[len(resultComponents)-1])
		}
	} else {
		log.Debug(ctx, "Latest Version From Updater: encountered error while determining latest version %q", err)
	}
	// If any error was encountered while determining the later
	// version, it is sufficient to return an empty string because
	// when this returned value is compared with the current version,
	// a mismatch will be detected and firmware update check will
	// return an error from the function that calls this current
	// function.
	return ""
}

// createServoDeviceFwUpdateCmd returns the specific servo device update command that is unique to different type of the servo board(device).
func createServoDeviceFwUpdateCmd(useContainer bool, device *tlw.ServoTopologyItem, forceUpdate bool, channel tlw.ServoFirmwareChannel) string {
	var cmd string
	if useContainer {
		cmd = fwUpdateForContainerCmd
	} else {
		cmd = fwUpdateCmd
	}
	cmd = fmt.Sprintf(cmd, device.Type, device.Serial, channel)
	if forceUpdate {
		cmd += fwUpdateForceCmdTail
	}
	return cmd
}

// updateServoDeviceFW is the detailed execution of the process of updating one particular servo board(device).
func updateServoDeviceFW(ctx context.Context, r execs.Runner, useContainer bool, device *tlw.ServoTopologyItem, forceUpdate bool, ignoreVersion bool, channel tlw.ServoFirmwareChannel) error {
	if !ignoreVersion && !needsUpdate(ctx, r, device, channel) {
		log.Info(ctx, "This servo device: %s does not need update", device.Type)
		return nil
	}
	updateCmd := createServoDeviceFwUpdateCmd(useContainer, device, forceUpdate, channel)
	log.Info(ctx, "Try to update servo fw of the device: %s", device.Type)
	// Kill any active updater processes before return.
	defer retry.WithTimeout(ctx, 0*time.Second, killActiveUpdaterProcessesTimeout, func() error {
		cmd := fmt.Sprintf(killActiveUpdatersCmd, device.Serial)
		if _, err := r(ctx, cmd); err != nil {
			log.Debug(ctx, "Fail to kill active update process")
			return errors.Annotate(err, "kill active update process").Err()
		}
		return nil
	}, "kill active update process")
	// Perform servo device firmware update.
	var fwUpdateStdOut string
	fwUpdateErr := retry.WithTimeout(ctx, 0*time.Second, fwUpdaterTimeout, func() error {
		var err error
		fwUpdateStdOut, err = r(ctx, updateCmd)
		return err
	}, "servo device fw update")
	if fwUpdateErr != nil {
		return errors.Annotate(fwUpdateErr, "update servo device fw").Err()
	}
	log.Debug(ctx, "Servo firmware update finished with output: %s", fwUpdateStdOut)
	log.Info(ctx, "Servo firmware update finished.")
	return nil
}

// runUpdateServoDeviceFwAttempt will update the specific servo board(device) based on the condition specified by the parameter once.
//
// if there is no error returned, then the update of this specific device is successful.
// if there is error returned, then the update is not successful.
func runUpdateServoDeviceFwAttempt(ctx context.Context, r execs.Runner, useContainer bool, device *tlw.ServoTopologyItem, forceUpdate bool, ignoreVersion bool, channel tlw.ServoFirmwareChannel) error {
	board := device.Type
	err := updateServoDeviceFW(ctx, r, useContainer, device, forceUpdate, ignoreVersion, channel)
	if err != nil {
		errMsg := err.Error()
		log.Debug(ctx, `(Not critical) fial to update %s; %s`, board, errMsg)
		for _, issueMessage := range servoUpdateIssueMessages {
			if strings.Contains(errMsg, issueMessage) {
				return errors.Annotate(err, "run update servo device fw attempt").Err()
			}
		}
	}
	if !ignoreVersion && !needsUpdate(ctx, r, device, channel) {
		fmt.Printf("%s servo firmware update successfully", device.Type)
		return nil
	}
	return errors.Reason("run update servo device fw attempt: the servo device still require updates or ignore version is being set to true").Err()
}

// FailedFwUpdateBoards will try to update every board (servo devices) within the servo topology.
//
// @return: slice of the board (servo device) that didn't update successfully.
func (fwUpdateDeviceReq *FwUpdateDeviceRequest) FailedFwUpdateBoards(ctx context.Context, r execs.Runner) []*tlw.ServoTopologyItem {
	failBoards := []*tlw.ServoTopologyItem{}
	useContainer := IsContainerizedServoHost(ctx, fwUpdateDeviceReq.ServoHostName)
	for _, device := range fwUpdateDeviceReq.Devices {
		if !topology.IsItemGood(ctx, device) {
			log.Debug(ctx, "%s does not have minimum required data to update its firmware", device.Type)
			continue
		}
		if !supported_servo_firmware_map[device.Type] {
			log.Debug(ctx, "%s is not supportive of servo firmware update.", device.Type)
			continue
		}
		updateErr := retry.LimitCount(ctx, fwUpdateDeviceReq.TryAttemptCount, 0*time.Second, func() error {
			return runUpdateServoDeviceFwAttempt(ctx, r, useContainer, device, fwUpdateDeviceReq.ForceUpdate, fwUpdateDeviceReq.IgnoreVersion, fwUpdateDeviceReq.FirmwareChannel)

		}, fmt.Sprintf("update %s's servo firmware", device.Type))
		if updateErr == nil {
			log.Debug(ctx, "%s servo firmware updated successfully.", device.Type)
			continue
		}
		// Normal update attempt failed.
		if fwUpdateDeviceReq.TryForceUpdateAfterFail {
			forceUpdateErr := retry.LimitCount(ctx, 1, 0*time.Second, func() error {
				return runUpdateServoDeviceFwAttempt(ctx, r, useContainer, device, true, fwUpdateDeviceReq.IgnoreVersion, fwUpdateDeviceReq.FirmwareChannel)

			}, fmt.Sprintf("update %s's servo firmware", device.Type))
			if forceUpdateErr == nil {
				log.Info(ctx, "%s servo firmware force-updated successfully.", device.Type)
				continue
			}
		}
		// Normal and force update attempt both failed.
		log.Info(ctx, "Fail update firmware for %s", device.Type)
		failBoards = append(failBoards, device)
	}
	return failBoards
}

// FwUpdateDeviceRequest is used for servo firmware update. It contains servo's information
// necessary to update each of the device on the servo.
type FwUpdateDeviceRequest struct {
	ServoHostName           string
	FirmwareChannel         tlw.ServoFirmwareChannel
	Devices                 []*tlw.ServoTopologyItem
	TryAttemptCount         int
	TryForceUpdateAfterFail bool
	ForceUpdate             bool
	IgnoreVersion           bool
}
