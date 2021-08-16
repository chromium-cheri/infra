// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"
	"fmt"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs/cros"
	"infra/cros/recovery/internal/log"
)

const (
	// The file indicates the labstation don't want to be rebooted via an
	// automated task if it presents.
	noRebootFlagFile = "/tmp/no_reboot"

	rebootFilePostfix = "_reboot"
	lockFilePostfix   = "_in_use"
	tempFileDir       = "/var/lib/servod/"

	// Threshold we decide to ignore a in_use file lock. In minutes.
	inUseFileExpireMins = 90
)

// noServoInUseLabstationActionExec checks if there is any servo is in use on labstation.
func noServoInUseLabstationActionExec(ctx context.Context, args *RunArgs) error {
	cmd := fmt.Sprintf("find %s*%s -mmin -%d", tempFileDir, lockFilePostfix, inUseFileExpireMins)
	r := args.Access.Run(ctx, args.DUT.Name, cmd)
	// Print finish result as we treat failure as no results.
	log.Debug(ctx, "Has reboot requests: finished with code: %d, error: %s", r.ExitCode, r.Stderr)
	v := strings.TrimRight(r.Stdout, "\n")
	if v == "" {
		log.Debug(ctx, "No servo is use found")
		return nil
	}
	return errors.Reason("no servo is in use: found %q servo uses", v).Err()
}

// isUpMoreHoursLabstationActionExec verify that Labstation is up for more than 6 hours.
func isUpMoreHoursLabstationActionExec(ctx context.Context, args *RunArgs) error {
	dur, err := cros.GetUptime(ctx, args.DUT.Name, args.Access)
	if err != nil {
		return errors.Annotate(err, "is up more 6 hours").Err()
	}
	h := dur.Hours()
	if h < 6 {
		return errors.Reason("is up more 6 hours: only %s is up", dur).Err()
	}
	return nil
}

// hasRebootRequestLabstationActionExec check if any dut used servo requested labstation reboot.
func hasRebootRequestsLabstationActionExec(ctx context.Context, args *RunArgs) error {
	cmd := fmt.Sprintf("find %s*%s", tempFileDir, rebootFilePostfix)
	r := args.Access.Run(ctx, args.DUT.Name, cmd)
	// Print finish result as we treat failure as no results.
	log.Debug(ctx, "Has reboot requests: finished with code: %d, error: %s", r.ExitCode, r.Stderr)
	v := strings.TrimRight(r.Stdout, "\n")
	if v == "" {
		return errors.Reason("labstation has reboot requests: not requests found").Err()
	}
	log.Info(ctx, "Found reboot requests: %q", v)
	return nil
}

// removeRebootRequestsLabstationActionExec removes reboot flag file requests.
func removeRebootRequestsLabstationActionExec(ctx context.Context, args *RunArgs) error {
	cmd := fmt.Sprintf("rm %s*%s", tempFileDir, rebootFilePostfix)
	r := args.Access.Run(ctx, args.DUT.Name, cmd)
	// Print finish result as we ignore any errors.
	log.Debug(ctx, "Has reboot requests: finished with code: %d, error: %s", r.ExitCode, r.Stderr)
	return nil
}

// hasNotNoRebootRequestLabstationActionExec check if request to prevent reboot is present.
func hasNotNoRebootRequestLabstationActionExec(ctx context.Context, args *RunArgs) error {
	cmd := fmt.Sprintf("find %s", noRebootFlagFile)
	r := args.Access.Run(ctx, args.DUT.Name, cmd)
	if r.ExitCode == 0 {
		return errors.Reason("no reboot request: found").Err()
	}
	log.Debug(ctx, "No reboot request file is not  found.")
	return nil
}

// rebootLabstationActionExec reboots the labstation with turn off the poower manager!!!!.
func rebootLabstationActionExec(ctx context.Context, args *RunArgs) error {
	// Prepare
	// We ignore failures from 'crossystem'. Although failure here is
	// unexpected, and could signal a bug, the point of the exercise is to paper
	// over problems; allowing this to fail would defeat the purpose.
	r := args.Access.Run(ctx, args.DUT.Name, "crossystem clear_tpm_owner_request=1")
	log.Debug(ctx, "Clean TMP before reboot: finished with code: %d, error: %s", r.ExitCode, r.Stderr)

	// Reboot
	if r := args.Access.Run(ctx, args.DUT.Name, cros.RebootCommand); r.ExitCode != 0 {
		return errors.Reason("match os version: fail read from device. exit:%d, %s", r.ExitCode, r.Stderr).Err()
	}
	// Remove reboot requests
	return nil
}

func init() {
	execMap["labstation_reboot"] = rebootLabstationActionExec
	execMap["labstation_is_up_6_hours"] = isUpMoreHoursLabstationActionExec
	execMap["labstation_no_servo_in_use"] = noServoInUseLabstationActionExec
	execMap["labstation_has_reboot_request"] = hasRebootRequestsLabstationActionExec
	execMap["labstation_remove_reboot_request"] = removeRebootRequestsLabstationActionExec
	execMap["labstation_hasnt_no_reboot_request"] = hasNotNoRebootRequestLabstationActionExec
}
