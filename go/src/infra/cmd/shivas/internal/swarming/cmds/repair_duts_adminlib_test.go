// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"bytes"
	"io"
	"testing"

	"github.com/maruel/subcommands"
	"github.com/stretchr/testify/assert"
	"go.chromium.org/infra/libs/skylab/buildbucket"
)

// test the getBuilderAndTaskName function to ensure it returns the correct builder and task name
func TestGetBuilderAndTaskNameAdminLib(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name                string
		cmd                 *repairDutsAdminLib
		expectedBuilderName string
		expectedTaskName    string
	}{
		{
			"normal repair job",
			&repairDutsAdminLib{
				bbBuilder: "repair",
			},
			"repair",
			string(buildbucket.Recovery),
		},
		{
			"verify job",
			&repairDutsAdminLib{
				bbBuilder:  "repair",
				onlyVerify: true,
			},
			"verify",
			string(buildbucket.Recovery),
		},
		{
			"deep repair job",
			&repairDutsAdminLib{
				bbBuilder:  "repair",
				deepRepair: true,
			},
			"repair",
			string(buildbucket.DeepRecovery),
		},
		{
			"Verify with deep-repair enabled",
			&repairDutsAdminLib{
				bbBuilder:  "repair",
				onlyVerify: true,
				deepRepair: true,
			},
			"verify",
			string(buildbucket.DeepRecovery),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actualBuilderName, actualTaskName := tc.cmd.getBuilderAndTaskName()
			if actualBuilderName != tc.expectedBuilderName {
				t.Errorf("unexpected buildername %s (expected %s) for cmd %v", actualBuilderName, tc.expectedBuilderName, tc.cmd)
			}

			if actualTaskName != tc.expectedTaskName {
				t.Errorf("unexpected taskname %s (expected %s) for cmd %v", actualTaskName, tc.expectedTaskName, tc.cmd)
			}
		})
	}
}

// mockApplication is a dummy implementation of subcommands.Application for testing
type mockApplication struct {
	subcommands.Application
	stderr bytes.Buffer
	stdout bytes.Buffer
}

func (m *mockApplication) GetErr() io.Writer {
	return &m.stderr
}
func (m *mockApplication) GetOut() io.Writer {
	return &m.stdout
}
func (m *mockApplication) GetName() string {
	return "shivas"
}

func TestInnerRun(t *testing.T) {
	t.Parallel()

	// Test case: no DUT names provided
	// expecting an error as no DUT names are provided.
	t.Run("no dut names", func(t *testing.T) {
		c := &repairDutsAdminLib{}
		app := &mockApplication{}
		args := []string{} // no dut names

		err := c.innerRun(app, args, nil)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "at least one hostname has to be provided")
		assert.Empty(t, app.stderr.String())
		assert.Empty(t, app.stdout.String())
	})

	// Test case: one DUT name provided, expecting an authentication
	// error due to the test environment setup.
	t.Run("one dut run expects auth error", func(t *testing.T) {
		c := &repairDutsAdminLib{
			bbBuilder: "repair",
		}

		app := &mockApplication{}
		args := []string{"dut1"}
		subcommandsEnv := subcommands.Env{}

		err := c.innerRun(app, args, subcommandsEnv)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to create HTTP client")
		assert.Empty(t, app.stderr.String())

		// Note: assertions for stdout and mock expectations are not added
		// as the test environment is not set up to mock various dependencies for auth.

		// Integration will be comprehensively tested manually with local Shivas build
	})
}
