// Copyright (c) 2016 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package system

import (
	"context"
	"runtime"
	"testing"

	"go.chromium.org/luci/common/testing/typed"
	"go.chromium.org/luci/common/tsmon"
)

func testCtx() context.Context {
	c := context.Background()
	c, _ = tsmon.WithDummyInMemory(c)
	return c
}

func TestMetrics_Uptime(t *testing.T) {
	c := testCtx()
	if diff := typed.Got(updateUptimeMetrics(c)).Want(nil).Diff(); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
	if u := uptime.Get(c); u <= 0 {
		t.Errorf("bad uptime %v", u)
	}
}

func TestMetrics_CPU(t *testing.T) {
	c := testCtx()
	if !cgoEnabled && runtime.GOOS == "darwin" {
		t.Skip("Requires CGO_ENABLED=1 on Mac")
	}

	if diff := typed.Got(updateCPUMetrics(c)).Want(nil).Diff(); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
	if count := cpuCount.Get(c); count <= 0 {
		t.Errorf("bad cpu count: %v", count)
	}

	// Small fudge factor because sometimes this isn't exact.
	const aBitLessThanZero = -0.001
	const oneHundredAndABit = 100.001

	v := cpuTime.Get(c, "user")
	if ok := v >= aBitLessThanZero; !ok {
		t.Errorf("low user time: %v", v)
	}
	if ok := v <= oneHundredAndABit; !ok {
		t.Errorf("high user time: %v", v)
	}

	v = cpuTime.Get(c, "system")
	if ok := v >= aBitLessThanZero; !ok {
		t.Errorf("low system time: %v", v)
	}
	if ok := v <= oneHundredAndABit; !ok {
		t.Errorf("high system time: %v", v)
	}

	v = cpuTime.Get(c, "idle")
	if ok := v >= aBitLessThanZero; !ok {
		t.Errorf("low idle time: %v", v)
	}
	if ok := v <= oneHundredAndABit; !ok {
		t.Errorf("high idle time: %v", v)
	}
}

func TestMetrics_Disk(t *testing.T) {
	c := testCtx()
	if runtime.GOOS == "darwin" {
		t.Skip("TestMetrics_Disk failing on Mac in CI is a known issue")
	}
	if diff := typed.Got(updateDiskMetrics(c)).Want(nil).Diff(); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}

	// A disk mountpoint that should always be present.
	path := "/"
	if runtime.GOOS == "windows" {
		path = `C:\`
	}

	free := diskFree.Get(c, path)
	total := diskTotal.Get(c, path)
	if ok := free <= total; !ok {
		t.Errorf("bad free %v and total %v disk usage", free, total)
	}

	iFree := inodesFree.Get(c, path)
	iTotal := inodesTotal.Get(c, path)
	if ok := iFree <= iTotal; !ok {
		t.Errorf("bad free inodes %v and total inodes %v", iFree, iTotal)
	}

	// Try to get a device from reported metrics. There might be multiple
	// devices reported, pick the one that has Non-Zero value for verification.
	var device string
	for _, cell := range tsmon.Store(c).GetAll(c) {
		if cell.MetricInfo.Name == diskWrite.Info().Name && cell.CellData.Value.(int64) > 0 {
			device = cell.CellData.FieldVals[0].(string)
			break
		}
	}

	if device == "" {
		t.Error("device should not be empty")
	}

	if v := diskRead.Get(c, device); v <= 0 {
		t.Errorf("disk read %v should be positive", v)
	}
	if v := diskReadCount.Get(c, device); v <= 0 {
		t.Errorf("disk read count %v should be positive", v)
	}
	if v := diskReadTimeSpent.Get(c, device); v <= 0 {
		t.Errorf("disk read time spent %v should be positive", v)
	}
	if v := diskWrite.Get(c, device); v <= 0 {
		t.Errorf("disk write %v should be positive", v)
	}
	if v := diskWriteCount.Get(c, device); v <= 0 {
		t.Errorf("disk write count %v should be positive", v)
	}
}

func TestMetrics_Memory(t *testing.T) {
	c := testCtx()

	if diff := typed.Got(updateMemoryMetrics(c)).Want(nil).Diff(); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}

	free := memFree.Get(c)
	total := memTotal.Get(c)
	if ok := free <= total; !ok {
		t.Errorf("bad disk space: free is %v, total is %v", free, total)
	}
}

func TestMetrics_Network(t *testing.T) {
	c := testCtx()
	if diff := typed.Got(updateMemoryMetrics(c)).Want(nil).Diff(); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}

	// A network interface that should always be present.
	iface := "lo"
	if runtime.GOOS == "windows" {
		return // TODO(dsansome): Figure out what this is on Windows.
	} else if runtime.GOOS == "darwin" {
		iface = "en0"
	}

	netUp.Get(c, iface)
	netDown.Get(c, iface)
}

func TestMetrics_Process(t *testing.T) {
	c := testCtx()
	if diff := typed.Got(updateMemoryMetrics(c)).Want(nil).Diff(); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
	if v := procCount.Get(c); v < 0 {
		t.Errorf("proc count should be non-negative: %v", v)
	}

	if runtime.GOOS != "windows" {
		if v := loadAverage.Get(c, 1); v < 0 {
			t.Errorf("load average should be non-negative: %v", v)
		}
		if v := loadAverage.Get(c, 5); v < 0 {
			t.Errorf("load average should be non-negative: %v", v)
		}
		if v := loadAverage.Get(c, 15); v < 0 {
			t.Errorf("load average should be non-negative: %v", v)
		}
	}
}

func TestMetrics_UnixTime(t *testing.T) {
	c := testCtx()
	if diff := typed.Got(updateUnixTimeMetrics(c)).Want(nil).Diff(); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
	if v := unixTime.Get(c); v <= 1257894000000 {
		t.Errorf("bad unix time %v", v)
	}
}

func TestMetrics_OSInformation(t *testing.T) {
	c := testCtx()
	if diff := typed.Got(updateOSInfoMetrics(c)).Want(nil).Diff(); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}

	if osName.Get(c, "") == "" {
		t.Error("os name must not be empty")
	}
	if osVersion.Get(c, "") == "" {
		t.Error("os version must not be empty")
	}
	if osArch.Get(c) == "" {
		t.Error("os arch must not be empty")
	}
}
