// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// crosBasePlan creates a plan which always need to pass in first attempt and chekc on critical not fixable checks.
// All action tell that something wrng and we cannot do anything with that.
func crosBasePlan() *Plan {
	return &Plan{
		CriticalActions: []string{
			"DUT has board info",
			"DUT has model info",
			"CrosToolRunner is up",
			"Start ADB container",
		},
		Actions: crosBaseActions(),
	}
}

func crosBaseActions() map[string]*Action {
	return map[string]*Action{
		"DUT has board info": {
			ExecName:      "dut_has_board_name",
			RunControl:    RunControl_RUN_ONCE,
			MetricsConfig: &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
		},
		"DUT has model info": {
			ExecName:      "dut_has_model_name",
			RunControl:    RunControl_RUN_ONCE,
			MetricsConfig: &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
		},
		"CrosToolRunner is up": {
			Docs: []string{
				"Verify that cros-tool-runner service is up and running, ",
				"the tool expected to start as part of system preparation.",
			},
			ExecName: "ctr_is_up",
		},
		"Start ADB container": {
			Docs: []string{
				"Pull and run adb-base container",
			},
			ExecName: "ctr_start_adb_container",
		},
	}
}
