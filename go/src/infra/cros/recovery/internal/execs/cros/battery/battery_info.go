// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package battery

import (
	"context"
	"fmt"
	"path"
	"strconv"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/cros/power"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"

	"go.chromium.org/luci/common/errors"
)

type batteryInfo struct {
	batteryPath      string
	chargeFull       float64
	chargeFullDesign float64
	HardwareState    tlw.HardwareState
}

const (
	// Attempts to try to read battery data
	readDataRetryCount = 3
	// Battery's minimum level to set the HardwareState to be Normal.
	batteryNormalLevel = 70
	// Battery's minimum level to set the HardwareState to be Acceptable.
	batteryAcceptableLevel = 40
)

// ReadBatteryInfo reads battery related information from the powerSupplyInfo struct in the power package
// and assign value to each of the field for the batteryInfo struct.
// returns an error when it cannot read related battery inforamtion.
func ReadBatteryInfo(ctx context.Context, args *execs.RunArgs) (*batteryInfo, error) {
	b := &batteryInfo{}
	for i := 0; i < readDataRetryCount; i++ {
		powerSupplyInfo, err := power.ReadPowerInfo(ctx, args)
		if err != nil {
			log.Debug(ctx, "(Not critical) %s", errors.Annotate(err, "read battery info").Err().Error())
			continue
		}
		b.batteryPath, err = powerSupplyInfo.ReadBatteryPath()
		if err != nil {
			log.Debug(ctx, "(Not critical) %s", errors.Annotate(err, "read battery info").Err().Error())
			continue
		}
		if b.batteryPath == "" {
			log.Info(ctx, "Battery path is not present")
			b.HardwareState = tlw.HardwareStateNotDetected
			return b, nil
		}
		log.Info(ctx, "Battery path: %s", b.batteryPath)
		b.chargeFull, err = b.readBatteryValueFromFile(ctx, args, "charge_full")
		if err != nil {
			log.Debug(ctx, "(Not critical) %s", errors.Annotate(err, "read battery info").Err().Error())
			continue
		}
		b.chargeFullDesign, err = b.readBatteryValueFromFile(ctx, args, "charge_full_design")
		if err != nil {
			log.Debug(ctx, "(Not critical) %s", errors.Annotate(err, "read battery info").Err().Error())
			continue
		}
		cycleCount, err := b.readBatteryValueFromFile(ctx, args, "cycle_count")
		if err != nil {
			log.Error(ctx, err.Error())
		}
		log.Debug(ctx, "Battery cycle_count %v", cycleCount)
		b.HardwareState = b.determineHardwareStatus(ctx)
		return b, nil
	}
	return b, errors.Reason("read battery info: cannot determine battery info").Err()
}

// readBatteryValueFromFile read battery related value from the given file name.
func (b *batteryInfo) readBatteryValueFromFile(ctx context.Context, args *execs.RunArgs, fileName string) (float64, error) {
	pathToRead := path.Join(b.batteryPath, fileName)
	cmd := fmt.Sprintf("cat %s", pathToRead)
	r := args.NewRunner(args.ResourceName)
	output, err := r(ctx, cmd)
	if err != nil {
		return -1, errors.Annotate(err, "read battery value from file").Err()
	}
	outputValue, err := strconv.ParseFloat(output, 64)
	if err != nil {
		return -1, errors.Annotate(err, "read battery value from file").Err()
	}
	return outputValue, nil
}

// determineHardwareStatus sets the hardwareState property of the batteryInfo struct
// based on the charging capacity of the DUT's battery.
//
// The logic for determining hardware state based on:
//   if capacity >= 70% then NORMAL
//   if capacity >= 40% then ACCEPTABLE
//   if capacity  < 40% then NEED_REPLACEMENT
func (b *batteryInfo) determineHardwareStatus(ctx context.Context) tlw.HardwareState {
	if b.chargeFull == 0 {
		log.Debug(ctx, "charge_full is 0. Skip update battery_state!")
		return tlw.HardwareStateUnspecified
	}
	if b.chargeFullDesign == 0 {
		log.Debug(ctx, "charge_full_design is 0. Skip update battery_state!")
		return tlw.HardwareStateUnspecified
	}
	capacity := (100 * b.chargeFull) / b.chargeFullDesign
	if capacity >= batteryNormalLevel {
		return tlw.HardwareStateNormal
	}
	if capacity >= batteryAcceptableLevel {
		return tlw.HardwareStateAcceptable
	}
	return tlw.HardwareStateNeedReplacement
}
