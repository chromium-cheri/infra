// Copyright (c) 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Skip running init() on darwin without cgo: it doesn't work at all. See also
// cmd/sysmon/cgo_check.go for the static assertion that we never build a sysmon
// binary in unsupported mode. We allow building this library though, to make
// "go test ./..." work even without CGo.

//go:build !darwin || cgo

package system

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/host"
)

// cgoRequiredOnDarwin exists as a compile time assertion that the build is
// either using cgo or targets non-darwin.
//
// We want to refuse building sysmon release binary on Darwin without cgo since
// it doesn't work correctly in that case. On non-darwin, we don't care if cgo
// is set or not.
//
// Note tests are setup to test all supported build modes. See system_test.go.
func cgoRequiredOnDarwin() {}

// init initializes initial value of metrics.
//
// init is places in this file because gopsutil API it uses just panics on
// Darwin with CGo.
func init() {
	bootTimeSecs, err := host.BootTime()
	if err != nil {
		panic(fmt.Sprintf("Failed to get system boot time: %s", err))
	}
	bootTime := time.Unix(int64(bootTimeSecs), 0)

	diskRead.SetFixedResetTime(bootTime)
	diskReadCount.SetFixedResetTime(bootTime)
	diskReadTimeSpent.SetFixedResetTime(bootTime)
	diskWrite.SetFixedResetTime(bootTime)
	diskWriteCount.SetFixedResetTime(bootTime)
	diskWriteTimeSpent.SetFixedResetTime(bootTime)
	netUp.SetFixedResetTime(bootTime)
	netDown.SetFixedResetTime(bootTime)
	netErrUp.SetFixedResetTime(bootTime)
	netErrDown.SetFixedResetTime(bootTime)
	netDropUp.SetFixedResetTime(bootTime)
	netDropDown.SetFixedResetTime(bootTime)

	cpuTimes, err := cpu.Times(false)
	if err != nil {
		panic(fmt.Sprintf("Failed to get initial CPU times: %s", err))
	}
	lastCPUTimes = cpuTimes[0]
}
