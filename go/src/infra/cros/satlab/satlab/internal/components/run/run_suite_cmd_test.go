// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package run

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"

	common_run "infra/cros/satlab/common/run"
	"infra/cros/satlab/common/site"
)

func TestValidateArgs(t *testing.T) {
	t.Parallel()

	type test struct {
		inputCommand *run
	}
	tests := []test{
		{
			&run{ // no test no suite
				runFlags: runFlags{
					board:     "zork",
					model:     "gumboz",
					milestone: "111",
					build:     "15329.6.0",
					satlabId:  "satlab-0wgatfqi21118003",
					pool:      "pool"},
			},
		},
		{
			&run{ // test and suite
				runFlags: runFlags{
					test:      "rlz_CheckPing.should_send_rlz_ping_missing",
					suite:     "rlz",
					harness:   "tauto",
					board:     "zork",
					model:     "gumboz",
					milestone: "111",
					build:     "15329.6.0",
					pool:      "pool"},
			},
		},
		{
			&run{ // test and testplan
				runFlags: runFlags{
					test:      "rlz_CheckPing.should_send_rlz_ping_missing",
					testplan:  "testplan.json",
					harness:   "tauto",
					board:     "zork",
					model:     "gumboz",
					milestone: "111",
					build:     "15329.6.0",
					pool:      "pool"},
			},
		},
		{
			&run{ // 'cft' test without harness
				runFlags: runFlags{
					test:      "rlz_CheckPing.should_send_rlz_ping_missing",
					board:     "zork",
					model:     "gumboz",
					milestone: "111",
					build:     "15329.6.0",
					satlabId:  "satlab-0wgatfqi21118003",
					pool:      "pool",
					cft:       true},
			},
		},
		{
			&run{ // no board
				runFlags: runFlags{
					suite:     "rlz",
					model:     "gumboz",
					milestone: "111",
					build:     "15329.6.0",
					satlabId:  "satlab-0wgatfqi21118003",
					pool:      "pool"},
			},
		},
		{
			&run{ // no pool
				runFlags: runFlags{
					suite:     "rlz",
					board:     "zork",
					model:     "gumboz",
					milestone: "111",
					build:     "15329.6.0",
					satlabId:  "satlab-0wgatfqi21118003"},
			},
		},
		{
			&run{ // drone passed as dim
				runFlags: runFlags{
					suite:     "rlz",
					board:     "zork",
					model:     "gumboz",
					milestone: "111",
					build:     "15329.6.0",
					satlabId:  "satlab-0wgatfqi21118003",
					pool:      "pool",
					addedDims: map[string]string{"drone": "not allowed"},
				},
			},
		},
	}

	for _, tc := range tests {
		err := tc.inputCommand.validateArgs()
		if err == nil {
			t.Errorf("Expected command to error")
		}
	}
}

// TestCreateRun tests that we appropriately parse the input to create a run
// object.
func TestCreateRun(t *testing.T) {
	type test struct {
		name         string
		inputCommand *run
		env          map[string]string
		expected     *common_run.Run
	}

	tests := []test{
		{
			name: "basic command translates correctly",
			inputCommand: &run{
				runFlags{
					image:     "R111-15329.6.0",
					model:     "gumboz",
					board:     "zork",
					pool:      "eli",
					suite:     "rlz",
					addedDims: map[string]string{"foo": "bar"},
				},
			},
			// internal
			env: map[string]string{site.UFSNamespaceEnv: "os"},
			expected: &common_run.Run{
				Image:     "R111-15329.6.0",
				Model:     "gumboz",
				Board:     "zork",
				Pool:      "eli",
				Suite:     "rlz",
				AddedDims: map[string]string{"foo": "bar"},
			},
		},
		{
			name: "partner private sets result config",
			inputCommand: &run{
				runFlags{
					private: true,
				},
			},
			// partner
			env: map[string]string{site.UFSNamespaceEnv: "os-partner"},
			expected: &common_run.Run{
				ResultsUploadConfig: site.PrivateRealmConfig(),
			},
		},
		{
			name:         "partner public doesn't set results config by default",
			inputCommand: &run{},
			// partner
			env:      map[string]string{site.UFSNamespaceEnv: "os-partner"},
			expected: &common_run.Run{},
		},
		{
			name: "internal users don't set results config",
			inputCommand: &run{
				runFlags{
					private: true,
				},
			},
			// internal
			env:      map[string]string{site.UFSNamespaceEnv: "os"},
			expected: &common_run.Run{},
		},
	}

	for _, tc := range tests {
		for k, v := range tc.env {
			t.Setenv(k, v)
		}

		got := tc.inputCommand.createRun()
		if diff := cmp.Diff(got, tc.expected, cmpopts.IgnoreUnexported(test_platform.Request_Params_ResultsUploadConfig{})); diff != "" {
			t.Errorf("diff in run cfg: %s", diff)
		}
	}
}
