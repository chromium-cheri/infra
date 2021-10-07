// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/cros/storage"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

// storageStateMap maps state from storageState type to tlw.HardwareState type
var storageStateMap map[storage.StorageState]tlw.HardwareState = map[storage.StorageState]tlw.HardwareState{
	storage.StorageStateNormal:    tlw.HardwareStateNormal,
	storage.StorageStateWarning:   tlw.HardwareStateAcceptable,
	storage.StorageStateCritical:  tlw.HardwareStateNeedReplacement,
	storage.StorageStateUndefined: tlw.HardwareStateUnspecified,
}

// doesProvideSmartStorageStatsExec confirms that it is able to provide smartStorage info and mark the dut if it needs replacement.
func doesProvideSmartStorageStatsExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	ss, err := storage.ReadStorageSmart(ctx, args, actionArgs)
	if err != nil {
		return errors.Annotate(err, "provide smart storage stats").Err()
	}
	log.Debug(ctx, "Detected storage type: %q", ss.StorageType)
	log.Debug(ctx, "Detected storage state: %q", ss.StorageState)
	convertedHardwareState, ok := storageStateMap[ss.StorageState]
	if !ok {
		return errors.Reason("provide smart storage stats: cannot find corresponding hardware state match in the map").Err()
	}
	if convertedHardwareState == tlw.HardwareStateUnspecified {
		return errors.Reason("provide smart storage stats: DUT storage did not detected or state cannot extracted").Err()
	}
	if convertedHardwareState == tlw.HardwareStateNeedReplacement {
		log.Debug(ctx, "Detected issue with storage on the DUT")
		args.DUT.Storage.State = tlw.HardwareStateNeedReplacement
		return errors.Reason("provide smart storage stats: hardware state need replacement").Err()
	}
	return nil
}

func init() {
	execs.Register("cros_does_provide_smart_storage_stats", doesProvideSmartStorageStatsExec)
}
