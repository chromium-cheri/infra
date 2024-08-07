// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"strings"
)

// DockerExec represents `docker exec`.
// Example of ExecCommand: ["bash", "-c", "echo $HOME && echo $PATH"] prints the
// value of environment variables $HOME and $PATH inside the container.
type DockerExec struct {
	Name        string   // name of container
	ExecCommand []string // command to be executed
}

func (c *DockerExec) Execute(ctx context.Context) (string, string, error) {
	args := []string{"exec", c.Name}
	args = append(args, c.ExecCommand...)
	return execute(ctx, dockerCmd, args)
}

type DockerInspect struct {
	Name   string
	Format string
}

func (c *DockerInspect) Execute(ctx context.Context) (string, string, error) {
	args := []string{"inspect"}
	if strings.TrimSpace(c.Format) != "" {
		args = append(args, "-f", c.Format)
	}
	args = append(args, c.Name)
	return execute(ctx, dockerCmd, args)
}
