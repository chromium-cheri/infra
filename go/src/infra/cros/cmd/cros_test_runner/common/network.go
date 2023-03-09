// Copyright 2023 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"context"
	"os"
	"os/exec"
	"strings"

	"go.chromium.org/luci/common/errors"
)

type ExecutionPlatform string

const (
	swarmingBotIdEnvName   = "SWARMING_BOT_ID"
	swarmingBotPrefixDrone = "crossk-"
	// Once builder is configured, the vmlab pool has a more strict prefix:
	// "chromeos-test-vmlab-" https://crrev.com/i/5266273
	swarmingBotPrefixGce = "chromeos-"

	// TODO(mingkong): consider moving these values to proto enum
	ExecutionplatformGce     ExecutionPlatform = "GCE"
	ExecutionplatformDrone   ExecutionPlatform = "Drone"
	ExecutionplatformUnknown ExecutionPlatform = "Unknown"
)

// GetHostIp returns the IP address that is accessible from outside the host
func GetHostIp() (string, error) {
	cmd := exec.Command("hostname", "-I")
	stdout, stderr, err := RunCommand(context.Background(), cmd, "hostname", nil, true)
	if err != nil {
		return "", errors.Annotate(err, "Unable to find localhost IP: "+stderr).Err()
	}
	if strings.TrimSpace(stdout) == "" {
		return "", errors.New("Unable to find localhost IP: hostname -I returns no results")
	}
	return strings.Fields(stdout)[0], nil
}

func GetExecutionPlatform() ExecutionPlatform {
	if lookup, found := os.LookupEnv(swarmingBotIdEnvName); found {
		if strings.HasPrefix(lookup, swarmingBotPrefixDrone) {
			return ExecutionplatformDrone
		}
		if strings.HasPrefix(lookup, swarmingBotPrefixGce) {
			return ExecutionplatformGce
		}
	}
	return ExecutionplatformUnknown
}
