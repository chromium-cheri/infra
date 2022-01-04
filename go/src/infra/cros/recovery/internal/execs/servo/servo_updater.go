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
	// // This is command to check whether the 'print' option for servo
	// // updater utility is available on the servo host. This option was
	// // added in R90.
	// servoUpdaterPrintCheckCMD = "servo_updater --help | grep print"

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
)

// Checks whether the servo update is required for the passed servo device.
func needsUpdate(ctx context.Context, runner execs.Runner, device *tlw.ServoTopologyItem, channel tlw.ServoFirmwareChannel, board string) bool {
	if isVersionOutdated(ctx, runner, device, channel, board) {
		log.Debug(ctx, "Needs Update: version is outdated, update needed.")
		return true
	}
	log.Debug(ctx, "Needs Update: Device Type is %q, update not needed.", device.Type)
	return false
}

// Checks whether the servo version is outdated for the passed servo device.
func isVersionOutdated(ctx context.Context, runner execs.Runner, device *tlw.ServoTopologyItem, channel tlw.ServoFirmwareChannel, board string) bool {
	cVersion := device.FwVersion
	log.Debug(ctx, "Is Version Outdated: current version is %q", cVersion)
	if cVersion == "" {
		return true
	}
	lVersion := latestVersionFromUpdater(ctx, runner, channel, board)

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
	}
	// If any error was encountered while determining the later
	// version, it is sufficient to return an empty string because
	// when this returned value is compared with the current version,
	// a mismatch will be detected and firmware update check will
	// return an error from the function that calls this current
	// function.
	return ""
}

const (
	// Commands to update FW for servo. Always reboot servo after update.
	fwUpdateCmdTail         = `-b %s -s %s -c %s --reboot`
	fwUpdateCmd             = `servo_updater ` + fwUpdateCmdTail
	fwUpdateForContainerCmd = `python /update_servo_firmware.py ` + fwUpdateCmdTail
	fwUpdateForceCmdTail    = ` --force `
)

// servoDeviceUpdateCmd returns the specific servo device update command that is unique to different type of the servo board(device).
func servoDeviceUpdateCmd(ctx context.Context, useContainer bool, device *tlw.ServoTopologyItem, forceUpdate bool, channel tlw.ServoFirmwareChannel) string {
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

const (
	// fwUpdateMaxDuration is the max time it allows for the firmware update command to execute before fail.
	fwUpdateMaxDuration = 120 * time.Second
	// killActiveUpdateProcessDuration is the max time it allows for the killing firmware active update process to execute before fail.
	killActiveUpdateProcessDuration = 30 * time.Second
	// Commands to kill active servo_updater
	activeUpdateCoreCmd  = `ps aux | grep -ie [s]ervo_updater |grep "%s" `
	activeUpdatePrintCmd = activeUpdateCoreCmd + `| awk '{print $2}' `
	killActiveUpdateCmd  = activeUpdatePrintCmd + `| xargs kill -9 `
)

// updateServoDeviceFW is the detailed execution of the process of updating one particular servo board(device).
func updateServoDeviceFW(ctx context.Context, args *execs.RunArgs, device *tlw.ServoTopologyItem, forceUpdate bool, ignoreVersion bool, channel tlw.ServoFirmwareChannel) error {
	r := args.NewRunner(args.DUT.ServoHost.Name)
	if !ignoreVersion && !needsUpdate(ctx, r, device, channel, device.Type) {
		log.Info(ctx, "This servo device: %s does not need update", device.Type)
		return nil
	}
	if device.Serial == "" {
		log.Info(ctx, "This servo device:L %s does not have a serial number, which means no update will be performed.", device.Type)
		return nil
	}
	updateCmd := servoDeviceUpdateCmd(ctx, IsContainerizedServoHost(ctx, args), device, forceUpdate, channel)
	log.Info(ctx, "Try to update servo fw of the device: %s", device.Type)
	var fwUpdateStdOut string
	fwUpdateErr := retry.WithTimeout(ctx, 0*time.Second, fwUpdateMaxDuration, func() error {
		var err error
		fwUpdateStdOut, err = r(ctx, updateCmd)
		return err
	}, "servo device fw update")
	defer retry.WithTimeout(ctx, 0*time.Second, killActiveUpdateProcessDuration, func() error {
		cmd := fmt.Sprintf(killActiveUpdateCmd, device.Serial)
		if _, err := r(ctx, cmd); err != nil {
			log.Debug(ctx, "Fail to kill active update process")
			return errors.Annotate(err, "kill active update process").Err()
		}
		return nil
	}, "kill active update process")
	if fwUpdateErr != nil {
		return errors.Annotate(fwUpdateErr, "update servo device fw").Err()
	}
	log.Debug(ctx, "Servo firmware update finished with output: %s", fwUpdateStdOut)
	log.Info(ctx, "Servo firmware update finished.")
	return nil
}

// servoUpdateIssueMessages is the list of known, tracking issue related to servo_updater.
var servoUpdateIssueMessages = []string{"Configuration not set"}

// runUpdateServoDeviceFwAttempt will update the specific servo board(device) based on the condition specified by the parameter.
//
// if there is no error returned, then the update of this specific device is successful.
// if there is error returned, then the update is not successful.
func runUpdateServoDeviceFwAttempt(ctx context.Context, args *execs.RunArgs, device *tlw.ServoTopologyItem, forceUpdate bool, ignoreVersion bool, channel tlw.ServoFirmwareChannel, tryCount int) error {
	r := args.NewRunner(args.DUT.ServoHost.Name)
	board := device.Type
	for i := 0; i < tryCount; i++ {
		message := `Starting attempt: %d (of %d) to update "%s".`
		if forceUpdate {
			message += ` with force`
		}
		log.Info(ctx, fmt.Sprintf(message, i+1, tryCount, board))
		err := updateServoDeviceFW(ctx, args, device, forceUpdate, ignoreVersion, channel)
		if err != nil {
			errMsg := err.Error()
			log.Debug(ctx, `(Not critical) fial to update %s; %s`, board, errMsg)
			for _, issueMessage := range servoUpdateIssueMessages {
				if strings.Contains(errMsg, issueMessage) {
					return errors.Annotate(err, "run update servo device fw attempt").Err()
				}
			}
		}
	}
	if !ignoreVersion && !needsUpdate(ctx, r, device, channel, board) {
		return nil
	}
	return errors.Reason("run update servo device fw attempt: the servo device still require updates or ignore version is being set to true").Err()
}

// support_servo_fw is the map for all the supported servo devices that are capable of updating its servo firmware.
var support_servo_fw = map[string]bool{
	"servo_v4":    true,
	"servo_v4p1":  true,
	"servo_micro": true,
	"c2d2":        true,
	"sweetberry":  true,
}

// failedFwUpdateBoards will try to update every board (servo devices) within the servo topology.
//
// @return: slice of the board (servo device) that didn't update successfully.
func failedFwUpdateBoards(ctx context.Context, args *execs.RunArgs, tryAttemptCount int, tryForceUpdateAfterFail bool, forceUpdate bool, ignoreVersion bool) []*tlw.ServoTopologyItem {
	failBoards := []*tlw.ServoTopologyItem{}
	allDevices := topology.AllDevices(args.DUT.ServoHost.ServoTopology)
	for _, device := range allDevices {
		if !topology.IsItemGood(ctx, device) {
			continue
		}
		if !support_servo_fw[device.Type] {
			continue
		}
		updateErr := runUpdateServoDeviceFwAttempt(ctx, args, device, forceUpdate, ignoreVersion, args.DUT.ServoHost.Servo.FirmwareChannel, tryAttemptCount)
		if updateErr == nil {
			continue
		}
		// Normal update attempt failed.
		if tryForceUpdateAfterFail {
			forceUpdateErr := runUpdateServoDeviceFwAttempt(ctx, args, device, true, ignoreVersion, args.DUT.ServoHost.Servo.FirmwareChannel, 1)
			if forceUpdateErr == nil {
				continue
			}
		}
		// Normal and force update attempt both failed.
		log.Info(ctx, "Fail update firmware for %s", device.Type)
		failBoards = append(failBoards, device)
	}
	return failBoards
}
