// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package satlab

import (
	"fmt"
	"strings"

	"infra/cros/cmd/satlab/internal/commands"
	"infra/cros/cmd/satlab/internal/parse"
	"infra/cros/cmd/satlab/internal/tasks"
)

// CommandArities is a map from subcommands to the number of
// components of the subcommand. For example "add" has arity 2
// because "add dut" is a complete command.
var commandArities = map[string]int{
	"add":    2,
	"get":    2,
	"delete": 2,
}

// KnownNullaryFlags is a set of flags that never take an argument
// in any context. One example is the -json flag.
var knownNullaryFlags = map[string]bool{
	"json": true,
}

// Entrypoint takes a list of command line arguments excluding argv[0] and delegates to the appropriate subcommand.
func Entrypoint(args []string) error {
	parsed, err := parse.ParseCommand(
		args,
		commandArities,
		knownNullaryFlags,
	)
	if err != nil {
		return fmt.Errorf("Entrypoint: %s", err)
	}

	// Check for the presence of the --use-drone-credential flag.
	// If the flag is present, get the drone credential and do stuff.
	serviceAccountJson := ""
	if _, ok := parsed.Flags["use-drone-credential"]; ok {
		content, err := commands.GetServiceAccountContent()
		if err != nil {
			return err
		}
		path, err := commands.MakeTempFile(content)
		if err != nil {
			return err
		}
		serviceAccountJson = path
	}

	// Get the name of the satlab DHB.
	dockerHostBoxIdentifier, err := commands.GetDockerHostBoxIdentifier()
	if err != nil {
		return err
	}
	satlabPrefix := fmt.Sprintf("satlab-%s", dockerHostBoxIdentifier)

	switch strings.ToLower(strings.Join(parsed.Command, " ")) {
	case "add dut":
		return tasks.AddDUT(serviceAccountJson, satlabPrefix, parsed)
	case "get dut":
		out, err := tasks.GetDUT(serviceAccountJson, satlabPrefix, parsed)
		if out != "" {
			fmt.Printf("%s\n", out)
		}
		return err
	case "delete dut":
		return tasks.DeleteDUT(serviceAccountJson, satlabPrefix, parsed)
	}

	return fmt.Errorf("unrecognized command: %s", strings.ToLower(strings.Join(parsed.Command, " ")))
}
