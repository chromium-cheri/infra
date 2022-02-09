// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

// updateCr50LabelExec will update the DUT's Cr50Phase state into the corresponding Cr50 state.
func updateCr50LabelExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.NewRunner(args.ResourceName)
	// Example of the rwVersion: `0.5.40`
	rwVersion, err := GetCr50FwVersion(ctx, r, CR50RegionRW)
	if err != nil {
		args.DUT.Cr50Phase = tlw.Cr50PhaseUnspecified
		return errors.Annotate(err, "update cr50 label").Err()
	}
	rwVersionComponents := strings.Split(rwVersion, ".")
	if len(rwVersionComponents) < 2 {
		args.DUT.Cr50Phase = tlw.Cr50PhaseUnspecified
		return errors.Reason("update cr50 label: the number of version component in the rw version is incorrect.").Err()
	}
	// Check the major version to determine prePVT vs PVT.
	// Ex:
	// rwVersionComponents: ["0", "5", "40"].
	// marjoRwVersion: integer value of 5.
	majorRwVersion, err := strconv.ParseInt(rwVersionComponents[1], 10, 64)
	if err != nil {
		args.DUT.Cr50Phase = tlw.Cr50PhaseUnspecified
		return errors.Annotate(err, "update cr50 label").Err()
	}
	if majorRwVersion%2 != 0 {
		// PVT image has a odd major version number.
		// prePVT image has an even major version number.
		args.DUT.Cr50Phase = tlw.Cr50PhasePVT
		log.Info(ctx, "update DUT's Cr50 to be %s", tlw.Cr50PhasePVT)
	} else {
		args.DUT.Cr50Phase = tlw.Cr50PhasePREPVT
		log.Info(ctx, "update DUT's Cr50 to be %s", tlw.Cr50PhasePREPVT)
	}
	return nil
}

// updateCr50KeyIdLabelExec will update the DUT's Cr50KeyEnv state into the corresponding Cr50 key id state.
func updateCr50KeyIdLabelExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.NewRunner(args.ResourceName)
	roKeyIDString, err := GetCr50FwKeyID(ctx, r, CR50RegionRO)
	if err != nil {
		args.DUT.Cr50KeyEnv = tlw.Cr50KeyEnvUnspecified
		return errors.Annotate(err, "update cr50 key id").Err()
	}
	// Trim "," due to the remaining of the regular expression.
	// Trim "0x" due to the restriction of golang's ParseInt only taking the hex number without "0x".
	// Ex:
	// Before Trim: "0xffffff,"
	// After Trim: "ffffff"
	roKeyIDString = strings.Trim(roKeyIDString, ",0x")
	roKeyID, err := strconv.ParseInt(roKeyIDString, 16, 64)
	if err != nil {
		args.DUT.Cr50KeyEnv = tlw.Cr50KeyEnvUnspecified
		return errors.Annotate(err, "update cr50 key id").Err()
	}
	if roKeyID&(1<<2) != 0 {
		args.DUT.Cr50KeyEnv = tlw.Cr50KeyEnvProd
		log.Info(ctx, "update DUT's Cr50 Key Env to be %s", tlw.Cr50KeyEnvProd)
	} else {
		args.DUT.Cr50KeyEnv = tlw.Cr50KeyEnvDev
		log.Info(ctx, "update DUT's Cr50 Key Env to be %s", tlw.Cr50KeyEnvDev)
	}
	return nil
}

const (
	// Reboot cmd will reboot the DUT, it will wait for the DUT's reboot to finish.
	dutRebootCmd = "reboot"
	// Reboot and exit cmd will reboot the DUT and exit the ssh immediately so that the runner
	// will not wait for it to finish rebooting
	dutRebootAndExitCmd = "reboot && exit"
)

// reflashCr50FwExec reflashes CR50 firmware and reboot AP from DUT side to wake it up.
//
// @params: actionArgs should be in the format of:
// Ex: ["flash_timeout:x", "wait_timeout:x", "wait_after_reboot:x"]
func reflashCr50FwExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	argsMap := execs.ParseActionArgs(ctx, actionArgs, execs.DefaultSplitter)
	// Timeout for executing the cr 50 fw flash command on the DUT. Default to be 120s.
	flashTimeout := argsMap.AsInt(ctx, "flash_timeout", 120)
	// Delay to wait for the fw flash command to be efftive. Default to be 30s.
	waitTimeout := argsMap.AsInt(ctx, "wait_timeout", 30)
	// Whether the program will wait for the reboot of the DUT to finish.
	waitAfterReboot := argsMap.AsBool(ctx, "wait_after_reboot", false)
	// Command to update cr50 firmware with post-reset and reboot the DUT.
	updateCmd := `gsctool -ap /opt/google/cr50/firmware/cr50.bin.%s`
	if args.DUT.Cr50Phase == tlw.Cr50PhasePREPVT {
		updateCmd = fmt.Sprintf(updateCmd, "prepvt")
	} else {
		updateCmd = fmt.Sprintf(updateCmd, "prod")
	}
	run := args.NewRunner(args.DUT.Name)
	// For "gsctool", we use the traditional runner because the exit code of both 0 and 1
	// indicates successful execution of the command.
	//
	// r.ExitCode == 0: All up to date, no update needed.
	// r.ExitCode == 1: Update completed, reboot required (errors includes GsctoolRequireRebootError tag).
	_, err := run(ctx, time.Duration(flashTimeout)*time.Second, updateCmd)
	if err != nil {
		errorCode, ok := errors.TagValueIn(execs.ErrCodeTag, err)
		if !ok {
			return errors.Annotate(err, "reflash cr 50 fw: cannot find error code").Err()
		}
		if errorCode != 1 {
			return errors.Annotate(err, "reflash cr 50 fw").Err()
		}
	}
	log.Debug(ctx, "cr 50 fw update successfully.")
	// reboot the DUT for the reflash of the cr 50 fw to be effective.
	var rebootCmd string
	var rebootTimeout time.Duration
	if waitAfterReboot {
		rebootCmd = dutRebootCmd
		rebootTimeout = 2 * time.Minute
	} else {
		rebootCmd = dutRebootAndExitCmd
		rebootTimeout = 5 * time.Second
	}
	out, err := run(ctx, rebootTimeout, rebootCmd)
	if execs.NoExitStatusErrorInternal.In(err) {
		// Client closed connected as rebooting.
		log.Debug(ctx, "Client exit as device rebooted: %s", err)
	} else if err != nil {
		return errors.Annotate(err, "reflash cr 50 fw").Err()
	}
	log.Debug(ctx, "Stdout: %s", out)
	time.Sleep(time.Duration(waitTimeout) * time.Second)
	return nil
}

func init() {
	execs.Register("cros_update_cr50_label", updateCr50LabelExec)
	execs.Register("cros_update_cr50_key_id_label", updateCr50KeyIdLabelExec)
	execs.Register("reflash_cr_50_fw", reflashCr50FwExec)
}
