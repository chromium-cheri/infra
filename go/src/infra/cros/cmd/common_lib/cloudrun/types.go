// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cloudrun provides cloud run specific functions.
package cloudrun

import "strings"

type CloudRunConfig struct {
	// CPU defaults to "1".
	// Can be 1, 2, 4, or 8.
	CPU string
	// Memory Limit. Ex: 1024Mi, 4Gi.
	Memory string
}

func (config *CloudRunConfig) ToArgs() []string {
	args := []string{}

	if config.CPU == "" {
		config.CPU = "1"
	}
	args = append(args, "--cpu", config.CPU)

	if config.Memory != "" {
		args = append(args, "--memory", config.Memory)
	}

	return args
}

type CloudRunTarget struct {
	Project string
	Region  string
	Name    string
}

type CloudRunContainer struct {
	Name    string
	Image   string
	Command string
	Args    []string
	Port    string
	Config  *CloudRunConfig
	Tag     string
}

func (container *CloudRunContainer) ToArgs() []string {
	args := []string{}

	if container.Tag != "" {
		args = append(args, "--tag", container.Tag, "--no-traffic")
	}

	args = append(args, []string{
		"--container", container.Name,
		"--image", container.Image,
		"--command", container.Command,
		"--args", strings.Join(container.Args, ","),
		"--port", container.Port,
		"--use-http2",
	}...)

	args = append(args, container.Config.ToArgs()...)

	return args
}
