// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package metrics gathers and report drone host performance data.
package metrics

import (
	"context"
	"fmt"
	"log"
	"time"

	"go.chromium.org/luci/common/tsmon"
	"go.chromium.org/luci/common/tsmon/metric"
	"go.chromium.org/luci/common/tsmon/types"
)

var (
	cpuLimit = metric.NewFloat("chromeos/skylab/drone_agent/cpu/limit",
		"The CPU count of a drone can use (e.g. 2 means 2 CPU). '-1' means no limit.",
		nil)
	cpuThrottledCount = metric.NewInt("chromeos/skylab/drone_agent/cpu/throttled_count",
		"The count that drone CPUs have been throttled.",
		nil)
	cpuTimeSecond = metric.NewFloat("chromeos/skylab/drone_agent/cpu/time",
		"The total time duration (in seconds) spent by drone CPUs in user+sys state.",
		&types.MetricMetadata{Units: types.Seconds})

	memLimitBytes = metric.NewInt("chromeos/skylab/drone_agent/memory/limit_in_bytes",
		"The memory limit of a drone (in Bytes). '-1' means no limit.",
		&types.MetricMetadata{Units: types.Bytes})
	memFailCount = metric.NewInt("chromeos/skylab/drone_agent/memory/fail_count",
		"The count of memory usage hits limits.",
		nil)
	memUsageBytes = metric.NewInt("chromeos/skylab/drone_agent/memory/usage_in_bytes",
		"The memory usage of a drone (in Bytes).",
		&types.MetricMetadata{Units: types.Bytes})
)

// cpuStat is the CPU performance data we are interested in.
type cpuStat struct {
	limit           float64
	throttledCount  int64
	usageTimeSecond float64
}

// memoryStat is the memory performance data we are interested in.
type memoryStat struct {
	limitBytes int64
	failCount  int64
	usageBytes int64
}

// Setup sets up the metrics.
func Setup(ctx context.Context, tsmonEndpoint, tsmonCredentialPath string) error {
	log.Printf("Setting up tsmon...")
	fl := tsmon.NewFlags()
	fl.Endpoint = tsmonEndpoint
	fl.Credentials = tsmonCredentialPath
	fl.Flush = tsmon.FlushAuto
	fl.Target.SetDefaultsFromHostname()

	if err := tsmon.InitializeFromFlags(ctx, &fl); err != nil {
		return fmt.Errorf("metric: setup tsmon: %s", err)
	}

	// The registered function will run every time automatically when tsmon
	// flush.
	tsmon.RegisterCallback(func(c context.Context) {
		if err := updateCPUMetrics(c); err != nil {
			log.Printf("Failed to update drone CPU metrics: %s", err)
		}
		if err := updateMemoryMetric(c); err != nil {
			log.Printf("Failed to update drone memory metrics: %s", err)
		}
	})
	return nil
}

// Shutdown stops the metrics.
func Shutdown(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	log.Printf("Shutting down metrics...")
	tsmon.Shutdown(ctx)
}

// updateCPUMetrics updates the drone CPU metrics.
func updateCPUMetrics(c context.Context) error {
	cpu, err := cgroupCPUStat()
	if err != nil {
		return fmt.Errorf("update CPU metrics: %s", err)
	}
	cpuLimit.Set(c, cpu.limit)
	cpuThrottledCount.Set(c, cpu.throttledCount)
	cpuTimeSecond.Set(c, cpu.usageTimeSecond)
	return nil
}

// updateMemoryMetric updates the drone memory metrics.
func updateMemoryMetric(c context.Context) error {
	mem, err := cgroupMemoryStat()
	if err != nil {
		return fmt.Errorf("update memory metrics: %s", err)
	}
	memLimitBytes.Set(c, mem.limitBytes)
	memFailCount.Set(c, mem.failCount)
	memUsageBytes.Set(c, mem.usageBytes)
	return nil
}
