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
	// Get nr_throttled from the control file "cpu.stat".
	stat, err := readCgroupFileContent("cpu", "cpu.stat")
	if err != nil {
		return nil, fmt.Errorf("cgroup CPU stat: %s", err)
	}
	for _, l := range strings.Split(stat, "\n") {
		kv := strings.Split(l, " ")
		if kv[0] == "nr_throttled" {
			cnt, err := strconv.ParseInt(strings.TrimRight(kv[1], "\n"), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("cgroup CPU stat: %s", err)
			}
			result.throttledCount = cnt
		}
	}
	// Get CPU usage from the control file "cpuacct.usage".
	usage, err := readCgroupFileContent("cpu", "cpuacct.usage")
	if err != nil {
		return nil, fmt.Errorf("cgroup CPU stat: %s", err)
	}
	u, err := strconv.ParseFloat(strings.TrimRight(usage, "\n"), 64)
	if err != nil {
		return nil, fmt.Errorf("cgroup CPU stat: %s", err)
	}
	result.usageTimeSecond = u / nanosecondPerSecond
	return &result, nil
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
