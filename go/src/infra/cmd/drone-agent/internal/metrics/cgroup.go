// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package metrics

import (
	"fmt"
	"io/ioutil"
	"os"
	"path"
	"strconv"
	"strings"
)

const nanosecondPerSecond = 1e9

// cgroupCPUStat returns the CPU performance data of the drone cgroup.
// See
// https://www.kernel.org/doc/html/latest/scheduler/sched-bwc.html#statistics
// and https://www.kernel.org/doc/Documentation/cgroup-v1/cpuacct.txt for the
// details of the cgroup control files used here.
func cgroupCPUStat() (*cpuStat, error) {
	result := cpuStat{}

	limit, err := cgroupCPULimit()
	if err != nil {
		return nil, fmt.Errorf("cgroup CPU stat: %s", err)
	}
	result.limit = limit

	// Get the count of throttled CPU scheduling request.
	// It's recorded in 'nr_throttled' field of the control file "cpu.stat".
	cnt, ok, err := parseFieldFromFileToInt("cpu", "cpu.stat", "nr_throttled")
	if err != nil {
		return nil, fmt.Errorf("cgroup CPU stat: %s", err)
	}
	if !ok { // Field not found, so guess the throttled count should be 0.
		cnt = 0
	}
	result.throttledCount = cnt

	// Get CPU usage from the control file "cpuacct.usage".
	usage, err := parseOneLineFileToInt("cpu", "cpuacct.usage")
	if err != nil {
		return nil, fmt.Errorf("cgroup CPU stat: %s", err)
	}
	result.usageTimeSecond = float64(usage) / nanosecondPerSecond
	return &result, nil
}

// cgroupMemoryStat returns the memoery performance data of the drone cgroup.
// See https://www.kernel.org/doc/html/latest/admin-guide/cgroup-v1/memory.html
// for the details of the cgroup control files used here.
func cgroupMemoryStat() (*memoryStat, error) {
	result := memoryStat{}

	limit, err := parseOneLineFileToInt("memory", "memory.limit_in_bytes")
	if err != nil {
		return nil, fmt.Errorf("cgroup memory stat: %s", err)
	}
	result.limitBytes = limit

	cnt, err := parseOneLineFileToInt("memory", "memory.failcnt")
	if err != nil {
		return nil, fmt.Errorf("cgroup memory stat: %s", err)
	}
	result.failCount = cnt

	usage, err := cgroupMemoryUsage()
	if err != nil {
		return nil, fmt.Errorf("cgroup memory stat: %s", err)
	}
	result.usageBytes = usage
	return &result, nil
}

// cgroupCPULimit gets the CPU limit.
// The limit value is the ratio of quota / period.
// It returns -1 to indicate there's no limit.
func cgroupCPULimit() (float64, error) {
	quota, err := parseOneLineFileToInt("cpu", "cpu.cfs_quota_us")
	if err != nil {
		return 0, fmt.Errorf("cgroup CPU limit: %s", err)
	}
	if quota == -1 { // No limit on CPU.
		return -1, nil
	}
	period, err := parseOneLineFileToInt("cpu", "cpu.cfs_period_us")
	if err != nil {
		return 0, fmt.Errorf("cgroup CPU limit: %s", err)
	}
	return float64(quota) / float64(period), nil
}

// parseFieldFromFileToInt parses a flatten key file and returns the value of a
// specified key as an integer.
func parseFieldFromFileToInt(controller, controlFile, fieldName string) (value int64, ok bool, err error) {
	c, err := readCgroupFileContent(controller, controlFile)
	if err != nil {
		return 0, false, fmt.Errorf("parse field %q from '%s/%s': %s", fieldName, controller, controlFile, err)
	}
	for _, l := range strings.Split(c, "\n") {
		kv := strings.Split(l, " ")
		if kv[0] == fieldName {
			v, err := strconv.ParseInt(strings.TrimRight(kv[1], "\n"), 10, 64)
			if err != nil {
				return 0, false, fmt.Errorf("parse field %q from '%s/%s': %s", fieldName, controller, controlFile, err)
			}
			return v, true, nil
		}
	}
	return 0, false, nil
}

// cgroupMemoryUsage returns the cgroup memory usage.
// We need to substract the cache memory size from the total usage to get the
// working set memory usage. This is also how 'docker stat' and K8s metrics
// does.
func cgroupMemoryUsage() (int64, error) {
	roughUsage, err := parseOneLineFileToInt("memory", "memory.usage_in_bytes")
	if err != nil {
		return 0, fmt.Errorf("cgroup memory usage: %s", err)
	}
	cacheSize, ok, err := parseFieldFromFileToInt("memory", "memory.stat", "total_inactive_file")
	if err != nil {
		return 0, fmt.Errorf("cgroup memory usage: %s", err)
	}
	if !ok {
		cacheSize = 0
	}
	return roughUsage - cacheSize, nil
}

// parseOneLineFileToInt parses a file has only one line to an integer.
func parseOneLineFileToInt(controller, controlFile string) (int64, error) {
	str, err := readCgroupFileContent(controller, controlFile)
	if err != nil {
		return 0, fmt.Errorf("parse one line file content to float: %s", err)
	}
	v, err := strconv.ParseInt(strings.TrimRight(str, "\n"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse one line file content to float: %s", err)
	}
	return v, nil
}

// readCgroupFileContent returns the content of a cgroup control file.
func readCgroupFileContent(controller, controlFile string) (string, error) {
	f, err := cgroupFile(controller, controlFile)
	if err != nil {
		return "", fmt.Errorf("read cgroup file '%s/%s': %s", controller, controlFile, err)
	}
	c, err := ioutil.ReadFile(f)
	if err != nil {
		return "", fmt.Errorf("read cgroup file '%s/%s': %s", controller, controlFile, err)
	}
	return string(c), nil
}

const baseDir = "/sys/fs/cgroup"

// cgroupFile returns the path of the specified cgroup control file.
func cgroupFile(controller, controlFile string) (string, error) {
	p := path.Join(baseDir, controller, controlFile)
	if _, err := os.Stat(p); err != nil {
		return "", err
	}
	return p, nil
}
