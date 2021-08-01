// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"os/exec"
	"strings"

	"go.chromium.org/luci/common/errors"
)

const (
	// ShivasPath is the path to the shivas tool.
	ShivasPath = "/usr/local/bin/shivas"

	// GetHostIdentifierPath is the path to the get_host_identifier script.
	getHostIdentifierPath = "/usr/local/bin/get_host_identifier"

	// DockerPath is the path to the wrapper around docker.
	dockerPath = "/usr/local/bin/docker"

	// Separator is the separator between the prefix and main part of the host.
	separator = "-"
)

type Decision int

const (
	Unknown Decision = iota
	Keep
	Reject
	// Modify is used only by replacing things.
	Modify
)

// GetHostIdentifier gets the host identifier value.
func GetDockerHostBoxIdentifier() (string, error) {
	out, err := exec.Command(getHostIdentifierPath).Output()
	if err != nil {
		return "", errors.Annotate(err, "get host identifier").Err()
	}
	s := string(out)
	return strings.TrimRight(s, "\n\t"), nil
}

// GetServiceAccountContent gets the content of the service account.
func GetServiceAccountContent() (string, error) {
	out, err := exec.Command(
		dockerPath,
		"exec",
		"drone",
		"/bin/cat",
		"/creds/service_accounts/skylab-drone.json",
	).Output()
	if err != nil {
		return "", errors.Annotate(err, "get service account content").Err()
	}
	s := string(out)
	return strings.TrimRight(s, "\n\t"), nil
}
