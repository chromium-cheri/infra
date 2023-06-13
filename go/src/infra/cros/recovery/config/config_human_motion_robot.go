// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"google.golang.org/protobuf/types/known/durationpb"
)

func humanMotionRobotPlan() *Plan {
	return &Plan{
		CriticalActions: []string{
			"hmr_state_broken",
			"Device is pingable",
			"cros_ssh",
			"hmr_state_working",
		},
		Actions: map[string]*Action{
			"Device is pingable": {
				ExecName:    "cros_ping",
				ExecTimeout: &durationpb.Duration{Seconds: 15},
				// TODO: Recovery with RPM power cycle on the touchhost.
			},
		},
	}
}
