// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"context"
	"strings"
	"time"

	"go.chromium.org/infra/cros/recovery/docker"
)

// DockerCommandExecutor implements the bols.CommandExecutor interface for executing
// commands within a Docker container.
type DockerCommandExecutor struct {
	ContainerName string
	DockerClient  docker.Client
}

// NewDockerCommandExecutor creates a new DockerCommandExecutor.
func NewDockerCommandExecutor(containerName string) (*DockerCommandExecutor, error) {
	ctx := context.Background()
	dockerClient, err := docker.NewClient(ctx)
	if err != nil {
		return nil, err
	}
	return &DockerCommandExecutor{
		ContainerName: containerName,
		DockerClient:  dockerClient,
	}, nil
}

// RunCommand executes a command within the Docker container and returns its standard output.
func (e *DockerCommandExecutor) RunCommand(ctx context.Context, timeout time.Duration, command string, args ...string) ([]byte, error) {
	execRequest := &docker.ExecRequest{
		Timeout: timeout,
		Cmd:     append([]string{command}, args...),
	}
	res, err := e.DockerClient.Exec(ctx, e.ContainerName, execRequest)
	if err != nil {
		return nil, err
	}
	return []byte(strings.TrimSpace(res.Stdout)), nil
}
