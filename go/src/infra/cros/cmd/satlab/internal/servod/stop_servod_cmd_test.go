// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package servod

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"

	"infra/cros/cmd/satlab/internal/components/ufs"
	"infra/cros/recovery/docker"
)

// TestStopServodCmd tests that given a command + docker/ufs client behavior we get expected end conditions
// specifically verify whether we report an error thrown, and what containers are expected to be running
func TestStopServodCmd(t *testing.T) {
	t.Parallel()

	type test struct {
		docker                 FakeDockerClient
		ufs                    ufs.UFSClient
		cmd                    stopServodRun
		expectContainerRunning []string
		expectCmdError         bool // whether we expect the commands' execution to result in error
	}

	tests := []test{
		{NewFakeDockerClient(false, false), &FakeUFSClient{}, stopServodRun{host: "office"}, []string{}, false},
		{NewFakeDockerClient(false, false), &FakeUFSClient{badData: true}, stopServodRun{host: "office"}, []string{}, true},
		{NewFakeDockerClient(false, false, "ufsDockerContainerName"), &FakeUFSClient{}, stopServodRun{host: "office"}, []string{}, false},
		{NewFakeDockerClient(false, false, "ufsDockerContainerName"), &FakeUFSClient{badData: true}, stopServodRun{host: "office"}, []string{"ufsDockerContainerName"}, true},
		{NewFakeDockerClient(false, false, "manualContainerName"), &FakeUFSClient{}, stopServodRun{host: "office", servodContainerName: "manualContainerName"}, []string{}, false},
		{NewFakeDockerClient(false, false, "manualContainerName"), &FakeUFSClient{}, stopServodRun{host: "office"}, []string{"manualContainerName"}, false},
	}

	for _, tc := range tests {
		err := tc.cmd.runOrchestratedCommand(context.Background(), &tc.docker, tc.ufs)

		if err != nil != tc.expectCmdError {
			t.Errorf("Expected error: %t, got error: %t, input: %+v", tc.expectCmdError, err != nil, tc)
		}

		expectedContainers, runningContainers := tc.expectContainerRunning, getKeys(tc.docker.runningContainers)
		if diff := cmp.Diff(expectedContainers, runningContainers); diff != "" {
			t.Errorf("Expected containers: %s, got containers: %s\ninput %+v", expectedContainers, runningContainers, tc)
		}
	}
}

func getKeys(m map[string]docker.ContainerArgs) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	return keys
}
