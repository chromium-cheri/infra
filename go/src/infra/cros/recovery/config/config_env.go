// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// addEnvActions adds actios for enviroments.
func addEnvActions(actions map[string]*Action) {
	am := map[string]*Action{
		"Is not a partner side": {
			Docs: []string{
				"Check if the process run for partner.",
			},
			ExecName:   "env_is_not_os_partner_namespace",
			RunControl: RunControl_RUN_ONCE,
		},
		"Is not cloudbot": {
			Docs: []string{
				"Check if the process doesn't run on cloudbot.",
			},
			ExecName:   "env_is_not_cloudbot",
			RunControl: RunControl_RUN_ONCE,
		},
	}
	for k, v := range am {
		if _, ok := actions[k]; ok {
			panic("duplicate key:" + k + " in actions")
		}
		actions[k] = v
	}
}
