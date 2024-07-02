// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"google.golang.org/protobuf/types/known/durationpb"
)

// amtRepairPlan describes the plan to repair AMT management
func amtRepairPlan() *Plan {
	return &Plan{
		CriticalActions: []string{
			"Set AMT state to BROKEN",
			"Device is pingable",
			"Device is sshable",
			"Set AMT state to WORKING",
		},
		Actions: map[string]*Action{
			"Device is pingable": {
				ExecName:    "cros_ping",
				ExecTimeout: &durationpb.Duration{Seconds: 15},
			},
			"Device is SSHable": {
				ExecName:    "cros_ssh",
				ExecTimeout: &durationpb.Duration{Seconds: 60},
			},
			"Set AMT state to BROKEN": {
				ExecName:    "amt_manager_state_broken",
				ExecTimeout: &durationpb.Duration{Seconds: 15},
			},
			"Set AMT state to WORKING": {
				ExecName:    "amt_manager_state_working",
				ExecTimeout: &durationpb.Duration{Seconds: 15},
			},
		},
	}
}
