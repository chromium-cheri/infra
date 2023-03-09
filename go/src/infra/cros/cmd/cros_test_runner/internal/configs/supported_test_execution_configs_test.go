// Copyright 2023 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package configs

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"infra/cros/cmd/cros_test_runner/common"
)

func TestGenerateHwConfigs(t *testing.T) {
	t.Parallel()
	Convey("GenerateHwConfigs", t, func() {
		ctx := context.Background()
		hwConfigs := GenerateHwConfigs(ctx, nil)

		So(hwConfigs, ShouldNotBeNil)
		So(hwConfigs.MainConfigs, ShouldNotBeNil)
		So(hwConfigs.CleanupConfigs, ShouldNotBeNil)
		So(len(hwConfigs.MainConfigs), ShouldBeGreaterThan, 0)
		So(len(hwConfigs.CleanupConfigs), ShouldBeGreaterThan, 0)
	})

	Convey("hwConfigsForPlatform for VM", t, func() {
		hwConfigs := hwConfigsForPlatform(nil, common.ExecutionplatformGce)

		So(hwConfigs.MainConfigs, ShouldContain, DutVmRelease_CrosDutVmExecutor)
		So(hwConfigs.CleanupConfigs, ShouldContain, DutVmRelease_CrosDutVmExecutor)
		So(hwConfigs.MainConfigs, ShouldNotContain, DutServerStart_CrosDutExecutor)
		So(hwConfigs.MainConfigs, ShouldNotContain, UpdateDutState_NoExecutor)
		So(hwConfigs.CleanupConfigs, ShouldNotContain, UpdateDutState_NoExecutor)
	})

	Convey("hwConfigsForPlatform for HW", t, func() {
		hwConfigs := hwConfigsForPlatform(nil, common.ExecutionplatformDrone)

		So(hwConfigs.MainConfigs, ShouldContain, DutServerStart_CrosDutExecutor)
		So(hwConfigs.MainConfigs, ShouldContain, UpdateDutState_NoExecutor)
		So(hwConfigs.CleanupConfigs, ShouldContain, UpdateDutState_NoExecutor)
		So(hwConfigs.MainConfigs, ShouldNotContain, DutVmRelease_CrosDutVmExecutor)
		So(hwConfigs.CleanupConfigs, ShouldNotContain, DutVmRelease_CrosDutVmExecutor)
	})
}
