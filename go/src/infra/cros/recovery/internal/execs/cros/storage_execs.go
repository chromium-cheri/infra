// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

func doesProvideSmartStorageStatsExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	ss, err := ParseStorageInfo(ctx, args, actionArgs)
	if err != nil {
		return errors.Annotate(err, "provide smart storage stats").Err()
	}
	log.Debug(ctx, "Detected storage type: %q", ss.storageType)
	log.Debug(ctx, "Detected storage state: %q", ss.storageState)
	convertedHardwareState := convertState(ss.storageState)
	if ss.storageState == storageStateUndefined || convertedHardwareState == tlw.HardwareStateUnspecified {
		return errors.Reason("provide smart storage stats: DUT storage did not detected or state cannot extracted").Err()
	}
	if convertedHardwareState == tlw.HardwareStateNeedReplacement {
		log.Debug(ctx, "Detected issue with storage on the DUT")
		args.DUT.Storage.State = tlw.HardwareStateNeedReplacement
	}
	return nil
}

// convertState maps state from storageState struct to tlw.HardwareState
func convertState(state storageState) tlw.HardwareState {
	if state == storageStateNomral {
		return tlw.HardwareStateNormal
	} else if state == storageStateWarning {
		return tlw.HardwareStateAcceptable
	} else if state == storageStateCritical {
		return tlw.HardwareStateNeedReplacement
	}
	return tlw.HardwareStateUnspecified
}

func init() {
	execs.Register("cros_does_provide_smart_storage_stats", doesProvideSmartStorageStatsExec)
}
