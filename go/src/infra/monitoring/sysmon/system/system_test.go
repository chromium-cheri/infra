// Copyright (c) 2016 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package system

import (
	"context"
	"runtime"
	"testing"

	"go.chromium.org/luci/common/tsmon"

	. "github.com/smartystreets/goconvey/convey"
)

// RunMetricsTest runs metrics unit tests.
//
// This is called from different code paths depending on build configuration.
// In particular, we want to test all build configurations the main sysmon
// binary can be built with, which are (see cmd/sysmon/cgo_check.go):
//  1. `darwin && cgo`.
//  2. `!darwin && cgo`.
//  3. `!darwin && !cgo`.
//
// Configuration `darwin && !cgo` is **not supported** by sysmon. The binary
// will fail to compile. But for convenience of running "go test ./..." we
// just skip all tests in this case.
//
// We assume tests are called twice like this:
//
//	CGO_ENABLED=0 go test ./...
//	CGO_ENABLED=1 go test  -run=TestCGo.* ./...
//
// This allowed to put tests that vitally depend on cgo into TestCGoXXX
// functions. These functions should do `t.Skip` if they detect they are
// called without cgo.
//
// It is up to the caller to decide if they want to support cgo on a particular
// platform. If they don't want cgo, they can skip CGO_ENABLED=1 test pass.
func RunMetricsTest(t *testing.T) {
	c := context.Background()
	c, _ = tsmon.WithDummyInMemory(c)

	Convey("Uptime", t, func() {
		So(updateUptimeMetrics(c), ShouldBeNil)
		So(uptime.Get(c), ShouldBeGreaterThan, 0)
	})

	Convey("CPU", t, func() {
		So(updateCPUMetrics(c), ShouldBeNil)
		So(cpuCount.Get(c), ShouldBeGreaterThan, 0)

		// Small fudge factor because sometimes this isn't exact.
		const aBitLessThanZero = -0.001
		const oneHundredAndABit = 100.001

		v := cpuTime.Get(c, "user")
		So(v, ShouldBeGreaterThanOrEqualTo, aBitLessThanZero)
		So(v, ShouldBeLessThanOrEqualTo, oneHundredAndABit)

		v = cpuTime.Get(c, "system")
		So(v, ShouldBeGreaterThanOrEqualTo, aBitLessThanZero)
		So(v, ShouldBeLessThanOrEqualTo, oneHundredAndABit)

		v = cpuTime.Get(c, "idle")
		So(v, ShouldBeGreaterThanOrEqualTo, aBitLessThanZero)
		So(v, ShouldBeLessThanOrEqualTo, oneHundredAndABit)
	})

	Convey("Disk", t, func() {
		So(updateDiskMetrics(c), ShouldBeNil)

		// A disk mountpoint that should always be present.
		path := "/"
		if runtime.GOOS == "windows" {
			path = `C:\`
		}

		free := diskFree.Get(c, path)
		total := diskTotal.Get(c, path)
		So(free, ShouldBeLessThanOrEqualTo, total)

		iFree := inodesFree.Get(c, path)
		iTotal := inodesTotal.Get(c, path)
		So(iFree, ShouldBeLessThanOrEqualTo, iTotal)

		// Try to get a device from reported metrics. There might be multiple
		// devices reported, pick the one that has Non-Zero value for verification.
		var device string
		for _, cell := range tsmon.Store(c).GetAll(c) {
			if cell.MetricInfo.Name == diskWrite.Info().Name && cell.CellData.Value.(int64) > 0 {
				device = cell.CellData.FieldVals[0].(string)
				break
			}
		}
		So(device, ShouldNotEqual, "")

		So(diskRead.Get(c, device), ShouldBeGreaterThan, 0)
		So(diskReadCount.Get(c, device), ShouldBeGreaterThan, 0)
		So(diskReadTimeSpent.Get(c, device), ShouldBeGreaterThan, 0)
		So(diskWrite.Get(c, device), ShouldBeGreaterThan, 0)
		So(diskWriteCount.Get(c, device), ShouldBeGreaterThan, 0)
		So(diskWriteTimeSpent.Get(c, device), ShouldBeGreaterThan, 0)
	})

	Convey("Memory", t, func() {
		So(updateMemoryMetrics(c), ShouldBeNil)

		free := memFree.Get(c)
		total := memTotal.Get(c)
		So(free, ShouldBeLessThanOrEqualTo, total)
	})

	Convey("Network", t, func() {
		So(updateNetworkMetrics(c), ShouldBeNil)

		// A network interface that should always be present.
		iface := "lo"
		if runtime.GOOS == "windows" {
			return // TODO(dsansome): Figure out what this is on Windows.
		} else if runtime.GOOS == "darwin" {
			iface = "en0"
		}

		netUp.Get(c, iface)
		netDown.Get(c, iface)
	})

	Convey("Process", t, func() {
		So(updateProcessMetrics(c), ShouldBeNil)
		So(procCount.Get(c), ShouldBeGreaterThan, 0)

		if runtime.GOOS != "windows" {
			So(loadAverage.Get(c, 1), ShouldBeGreaterThan, 0)
			So(loadAverage.Get(c, 5), ShouldBeGreaterThan, 0)
			So(loadAverage.Get(c, 15), ShouldBeGreaterThan, 0)
		}
	})

	Convey("Unix time", t, func() {
		So(updateUnixTimeMetrics(c), ShouldBeNil)
		So(unixTime.Get(c), ShouldBeGreaterThan, int64(1257894000000))
	})

	Convey("OS information", t, func() {
		So(updateOSInfoMetrics(c), ShouldBeNil)

		So(osName.Get(c, ""), ShouldNotEqual, "")
		So(osVersion.Get(c, ""), ShouldNotEqual, "")
		So(osArch.Get(c), ShouldNotEqual, "")
	})
}

// TestMetrics tests all metrics supported by the platform.
//
// Tests that require CGo are skipped. On CI builders they will be ran through
// TestCGoMetrics in a separate pass.
func TestMetrics(t *testing.T) {
	if runtime.GOOS == "darwin" && !cgoEnabled {
		t.Skip("CGO_ENABLED=1 is required on Darwin")
	} else {
		RunMetricsTest(t)
	}
}

// TestCGoMetrics tests metrics that depend on CGo.
//
// Due to how CI builders run tests, this test is actually called twice:
// 1. Once with CGO_ENABLED=0. The test should do nothing.
// 2. The second time with CGO_ENABLED=1. The test should actually run now.
func TestCGoMetrics(t *testing.T) {
	if !cgoEnabled {
		t.Skip("CGO_ENABLED is 0")
	} else {
		RunMetricsTest(t)
	}
}
