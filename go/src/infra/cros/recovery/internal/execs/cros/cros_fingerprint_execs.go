// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// checkFingerprintInfo confirms that fingerprint mcu and sensor from probing the fpmcu match the fingerprint board found in cros_config.
func checkFingerprintInfo(board, mcu, sensor string) bool {
	// TODO: This table must be updated when new boards are added to match go/cros-fingerprint-docs#mcu-sensor-table.
	// Please use go/cros-fp-bug template and assign to chromeos-fingerprint@google.com
	validCombinations := map[string]map[string]string{
		"bloonchipper": {"stm32f412": "^21[a-d]$"},
		"dartmonkey":   {"stm32h7x3": "^140[a-d]$"},
		"helipilot":    {"NPCX99FP": "^21[a-d]$"},
		"buccaneer":    {"NPCX99FP": "^4f4f$"},
		"None":         {"None": "^None$"},
	}

	if mcus, ok := validCombinations[board]; ok {
		if sensors, ok := mcus[mcu]; ok {
			re := regexp.MustCompile(sensors)
			return re.MatchString(sensor)
		}
	}

	return false

}

// collectFingerprint read fingerprint_mcu, fingerprint_board, and fingerprint_sensor from dut to inventory.
//
// Find the fingerprint info with commands and set it on ChromeOS struct
func collectFingerprint(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()

	cros := info.GetChromeos()
	if cros == nil {
		return errors.Reason("collect fingerprint: only for chromeos devices").Err()
	}

	log.Debugf(ctx, "fingerprint info before update: %s", cros.GetFingerprint())

	// command to grab the fingerprint_board from dut
	const boardCmd = `cros_config /fingerprint board`
	board, err := r(ctx, info.GetExecTimeout(), boardCmd)
	if err != nil {
		return errors.Annotate(err, "collect fingerprint_board").Err()
	}
	if board == "" {
		board = "None"
	}

	// command to grab the fingerprint_mcu from dut
	const mcuCmd = `ectool --name=cros_fp chipinfo | awk '/name:/{print $2}'`
	mcu, err := r(ctx, info.GetExecTimeout(), mcuCmd)
	if err != nil {
		return errors.Annotate(err, "collect fingerprint_mcu").Err()
	}
	if mcu == "" {
		mcu = "None"
	}

	// command to grab the fingerprint_sensor from dut
	const sensorCmd = `ectool --name=cros_fp fpinfo | awk '/Fingerprint sensor:/{print $8}'`
	sensor, err := r(ctx, info.GetExecTimeout(), sensorCmd)
	if err != nil {
		return errors.Annotate(err, "collect fingerprint_sensor").Err()
	}
	if sensor == "" {
		sensor = "None"
	}

	if checkFingerprintInfo(board, mcu, sensor) {
		cros.Fingerprint.Board = strings.ToUpper(board)
		cros.Fingerprint.Mcu = strings.ToUpper(mcu)
		cros.Fingerprint.Sensor = strings.ToUpper(sensor)
		log.Debugf(ctx, "fingerprint set to: %s", cros.GetFingerprint())
		return nil
	}
	return errors.Reason("Unexpected fingerprint hw/sw combo. Board: %s, Mcu:%s, Sensor: %s", board, mcu, sensor).Err()
}

func init() {
	execs.Register("cros_collect_fingerprint", collectFingerprint)
}
