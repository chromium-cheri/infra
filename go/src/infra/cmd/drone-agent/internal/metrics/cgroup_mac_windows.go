// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build windows || darwin
// +build windows darwin

package metrics

import (
	stats "github.com/containerd/cgroups/stats/v1"
)

func cgroupStats() (*stats.Metrics, error) {
	panic("Mac and Windows are not supported")
}
