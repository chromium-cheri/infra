// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows
// +build !windows

package metrics

import (
	"fmt"

	"github.com/containerd/cgroups"
	stats "github.com/containerd/cgroups/stats/v1"
)

// cgroupStats gets the stats for the root cgroup of the drone.
func cgroupStats() (*stats.Metrics, error) {
	control, err := cgroups.Load(cgroups.V1, cgroups.StaticPath("/"))
	if err != nil {
		return nil, fmt.Errorf("loading root cgroup status: %s", err)
	}
	stats, err := control.Stat(cgroups.IgnoreNotExist)
	if err != nil {
		return nil, fmt.Errorf("loading root cgroup status: %s", err)
	}
	return stats, nil
}
