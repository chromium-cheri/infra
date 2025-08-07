// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package parser parses command-line arguments.
package parser

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"go.chromium.org/infra/cros/cmd/cft/dt-converter/internal/helper"
	"go.chromium.org/infra/cros/cmd/cft/dt-converter/internal/runner"
)

const (
	helpDescription = `dt-converter tool
Supported commands:
  help: Prints this help message.
  run: Executes the data conversion with specified parameters.`
)

// stringSlice is a custom type to handle multiple string flags.
type stringSlice []string

// String returns the string representation of the stringSlice.
func (i *stringSlice) String() string {
	return strings.Join(*i, ",")
}

// Set appends the given value to the stringSlice.
func (i *stringSlice) Set(value string) error {
	*i = append(*i, value)
	return nil
}

// ParseArgs parses command-line arguments and returns a Runner.
func ParseArgs(args []string) (runner.Runner, error) {
	// Define command-line flags
	runCmd := flag.NewFlagSet("run", flag.ExitOnError)

	var units stringSlice
	runCmd.Var(&units, "unit", "List of unit names")

	var lsnexuses stringSlice
	runCmd.Var(&lsnexuses, "lsnexus", "List of lsnexus names")

	var modes stringSlice
	runCmd.Var(&modes, "mode", "List of conversion modes")

	labserviceFlag := runCmd.String("labservice", "", "Labservice address")
	logDir := runCmd.String("logs", "logs", "Path to log directory.")

	// Parse command-line arguments
	if len(args) < 2 {
		return nil, errors.New(helpDescription)
	}

	switch args[1] {
	case "help":
		return helper.New(), nil
	case "run":
		err := runCmd.Parse(args[2:])
		if err != nil {
			return nil, fmt.Errorf("failed to parse run command flags: %v", err)
		}

		// Validate required flags
		if len(units) == 0 || len(modes) == 0 || *labserviceFlag == "" {
			runCmd.PrintDefaults()
			return nil, fmt.Errorf("unit, mode and labservice flags are required for the run command")
		}

		if !strings.Contains(*labserviceFlag, ":") {
			runCmd.PrintDefaults()
			return nil, fmt.Errorf("labservice flag must contain a name and a port (e.g., localhost:145)")
		}

		// Create and return the converter runner
		return runner.NewRunCommand(units, lsnexuses, modes, *labserviceFlag, *logDir), nil
	default:
		return nil, errors.New(helpDescription)
	}
}
