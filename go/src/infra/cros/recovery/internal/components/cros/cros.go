// Copyright 2021 The Chromium OS Authors. All rights reserved.  Use
// of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
	"infra/cros/recovery/internal/components/cros/power"
	"infra/cros/recovery/internal/components/servo"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

const (
	// The percentage of the battery that is considered to be not
	// enough.
	MinimumBatteryLevel = 80
)

// RecoveryModeRequiredPDOff examines whether servo_v4 role needs to
// snk when booting into recovery mode.
func RecoveryModeRequiredPDOff(ctx context.Context, run components.Runner, pinger components.Pinger, servod components.Servod, dut *tlw.Dut) (bool, error) {
	expectBattery := dut.GetChromeos().GetBattery() != nil
	if !expectBattery {
		log.Debugf(ctx, "recovery mode required PD off: DUT is not expected to have the battery")
		return false, nil
	}
	if p, err := power.ReadPowerInfo(ctx, run); err == nil {
		expectBattery, _ = p.HasBattery()
	}
	if !expectBattery {
		return false, nil
	}
	if pdControlSupported, err := servo.ServoSupportsBuiltInPDControl(ctx, servod); err != nil {
		return false, errors.Annotate(err, "require sink mode in recovery").Err()
	} else if !pdControlSupported {
		log.Debugf(ctx, "Require Sink Mode in Recovery: power delivery is no tsupported on this servo, snk mode is not needed for recovery.")
		return false, nil
	}
	if batteryLevel, err := servo.BatteryChargePercent(ctx, servod); err != nil {
		return false, errors.Reason("require sink mode in recovery: could not read the battery level using servod control.").Err()
	} else if batteryLevel < MinimumBatteryLevel {
		log.Debugf(ctx, "require sink mode in recovery: battery level %d is less than the thresold %d. We will attempt to boot host in recovery mode without changing servo to snk mode. Please note that the host may not be able to see usb drive in recovery mode later due to servo not in snk mode.", batteryLevel, MinimumBatteryLevel)
	}
	return true, nil
}

// ProcessUptime parses the uptime component from the value passed as
// the parameters, and returns its value interpreted as Duration.
func ProcessUptime(uptimeVal string) (*time.Duration, error) {
	// uptimePattern is a decimal number, possibly containing a decimal point.
	uptimePattern := regexp.MustCompile(`^\s*(\d+\.?\d*)\s+(\d+\.?\d*)\s*$`)
	parts := uptimePattern.FindStringSubmatch(uptimeVal)
	if len(parts) != 3 {
		// 'parts' consists of the complete match, as well as the two
		// captured groups for the two numerical quantities returned
		// upon reading /proc/uptime. Hence, in a correct read, the
		// array should have exactly three elements.
		return nil, errors.Reason("process uptime: fail to read value from %s", uptimeVal).Err()
	}
	dur, err := time.ParseDuration(fmt.Sprintf("%ss", parts[1]))
	if err != nil {
		return nil, errors.Annotate(err, "process uptime").Err()
	}
	return &dur, nil
}

// DeviceMainStoragePath returns the path of the main storage device
// on the DUT.
func DeviceMainStoragePath(ctx context.Context, run components.Runner) (string, error) {
	mainStorageCMD := ". /usr/sbin/write_gpt.sh; . /usr/share/misc/chromeos-common.sh; load_base_vars; get_fixed_dst_drive"
	mainStorage, err := run(ctx, time.Minute, mainStorageCMD)
	if err != nil {
		return "", errors.Annotate(err, "device storage path").Err()
	}
	return mainStorage, nil
}

// IsItTimeToRunBadBlocksRO determines if it is time to run the RO
// badblock again on this device.
func IsItTimeToRunBadBlocksRO(ctx context.Context) error {
	// TODO: complete the implementation of this function using the
	// information about when the last time RO bad-blocks was run for
	// this device. This is captured by bug b/242584223. The default
	// value of 'nil' returned here will cause the badblocks check to
	// always be run. This does not have any affect on the correctness
	// of badblocks audit, it just will execute the audit even when it
	// is not required.
	return nil
}

// IsItTimeToRunBadBlocksRW determines if it is time to run the RW
// badblock again on this device.
func IsItTimeToRunBadBlocksRW(ctx context.Context) error {
	// TODO: complete the implementation of this function using the
	// information about when the last time RW bad-blocks was run for
	// this device. This is captured by bug b/242584223. The default
	// value of 'nil' returned here will cause the badblocks check to
	// always be run. This does not have any affect on the correctness
	// of badblocks audit, it just will execute the audit even when it
	// is not required.
	return nil
}

// Commands for RO and RW badblock execution.
var badBlockCommands = map[string]string{
	"rw": "badblocks -e 100 -nsv -b 4096 %s",
	"ro": "badblocks -e 100 -s -b 512 %s",
}

// RunBadBlocksCheck executes the badblocks check on device.
func RunBadBlocksCheck(ctx context.Context, run components.Runner, timeout time.Duration, mainStorage string, badBlocksMode string) (string, error) {
	if badBlockCommands[badBlocksMode] == "" {
		return "", errors.Reason("run bad blocks check: unknown badblocks mode %q", badBlocksMode).Err()
	}
	badBlocksCmd := fmt.Sprintf(badBlockCommands[badBlocksMode], mainStorage)
	log.Debugf(ctx, "Run Bad Blocks Check: executing command %q", badBlocksCmd)
	cmdResult, err := run(ctx, timeout, badBlocksCmd)
	if err != nil {
		return "", errors.Annotate(err, "run bad blocks check").Err()
	}
	if cmdResult != "" {
		// Following the logic from legacy repair, a non-empty result
		// from execution of badblocks is not good.
		log.Debugf(ctx, "Run Bad Blocks Check: non-empty result of badblocks command is %q", badBlocksCmd)
		return cmdResult, errors.Reason("run bad blocks check: badblocks output is non empty: %q", cmdResult).Err()
	}
	return "", nil
}
