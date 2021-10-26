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

// batteryInfo struct holds info regarding the battery of the DUT.
//
// batteryPath : path of the battery file.
// chargeFull  : full capacity of the battery now.
// chargeFullDesign : designed full capcaity of the battery.
// hardwareState    : battery hardware state determined by the battery info.
type batteryInfo struct {
	BatteryPath      string
	ChargeFull       float64
	ChargeFullDesign float64
	CycleCount       float64
	HardwareState    tlw.HardwareState
}

const (
	// name of the file that contains the ChargeFull information regarding DUT's battery.
	batteryChargeFullFileName = "charge_full"
	// name of the file that contains the ChargeFullDesign information regarding DUT's battery.
	batteryChargeFullDesignFileName = "charge_full_design"
	// name of the file that contains the cycle count information regarding DUT's battery.
	cycleCountFileName = "cycle_count"
)

// ReadBatteryInfo reads battery related information from the powerSupplyInfo struct in the power package
// and assign value to each of the field for the batteryInfo struct.
// returns an error when it cannot read related battery information.
func ReadBatteryInfo(ctx context.Context, args *execs.RunArgs) (*batteryInfo, error) {
	b := &batteryInfo{}
	powerSupplyInfo, err := power.ReadPowerInfo(ctx, args)
	if err != nil {
		return nil, errors.Annotate(err, "read battery info").Err()
	}
	b.BatteryPath, err = powerSupplyInfo.ReadBatteryPath()
	if err != nil {
		return nil, errors.Annotate(err, "read battery info").Err()
	}
	if b.BatteryPath == "" {
		log.Info(ctx, "Battery path is not present")
		b.HardwareState = tlw.HardwareStateNotDetected
		return b, nil
	}
	log.Info(ctx, "Battery path: %s", b.BatteryPath)
	b.ChargeFull, err = b.readBatteryValueFromFile(ctx, args, batteryChargeFullFileName)
	if err != nil {
		return nil, errors.Annotate(err, "read battery info").Err()
	}
	b.ChargeFullDesign, err = b.readBatteryValueFromFile(ctx, args, batteryChargeFullDesignFileName)
	if err != nil {
		return nil, errors.Annotate(err, "read battery info").Err()
	}
	b.CycleCount, err = b.readBatteryValueFromFile(ctx, args, cycleCountFileName)
	if err != nil {
		log.Error(ctx, err.Error())
	}
	log.Debug(ctx, "Battery cycle_count %v", b.CycleCount)
	return b, nil
}

// readBatteryValueFromFile read battery related value from the given file name.
func (b *batteryInfo) readBatteryValueFromFile(ctx context.Context, args *execs.RunArgs, fileName string) (float64, error) {
	pathToRead := path.Join(b.BatteryPath, fileName)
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

const (
	// Battery's minimum level to set the HardwareState to be Normal.
	auditCapacityNormalLevel = 70
	// Battery's minimum level to set the HardwareState to be Acceptable.
	auditCapacityAcceptableLevel = 40
)

// DetermineHardwareStatus determines the battery hardwareState
// based on the charging capacity of the DUT's battery.
//
// The logic for determining hardware state based on:
//   if capacity >= 70% then NORMAL
//   if capacity >= 40% then ACCEPTABLE
//   if capacity  < 40% then NEED_REPLACEMENT
func DetermineHardwareStatus(ctx context.Context, chargeFull float64, chargeFullDesign float64) tlw.HardwareState {
	if chargeFull == 0 {
		log.Debug(ctx, "charge_full is 0. Skip update battery_state!")
		return tlw.HardwareStateUnspecified
	}
	if chargeFullDesign == 0 {
		log.Debug(ctx, "charge_full_design is 0. Skip update battery_state!")
		return tlw.HardwareStateUnspecified
	}
	capacity := (100 * chargeFull) / chargeFullDesign
	if capacity >= auditCapacityNormalLevel {
		return tlw.HardwareStateNormal
	}
	if capacity >= auditCapacityAcceptableLevel {
		return tlw.HardwareStateAcceptable
	}
	return tlw.HardwareStateNeedReplacement
}
