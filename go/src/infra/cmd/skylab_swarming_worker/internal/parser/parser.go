// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package parser provides Go bindings for running autotest_status_parser.
package parser

import (
	"os/exec"

	"go.chromium.org/luci/common/errors"
)

// Config contains information needed to run the parser command.
type Config struct {
	ParserPath string
	ResultsDir string
}

// ParseResults calls autotest_status_parser and returns its stdout.
func ParseResults(c Config) ([]byte, error) {
	cmd, err := parseCommand(c)
	if err != nil {
		return nil, err
	}
	output, err := cmd.Output()
	if err != nil {
		return nil, errors.Annotate(err, "autotest_status_parser run failed").Err()
	}
	return output, nil
}

// parseCommand creates an exec.Cmd for running the results parser.
func parseCommand(c Config) (*exec.Cmd, error) {
	if c.ParserPath == "" {
		return nil, errors.New("No autotest_status_parser binary specified")
	}
	if c.ResultsDir == "" {
		return nil, errors.New("No results directory provided for parsing")
	}

	return exec.Command(c.ParserPath, c.ResultsDir), nil
}
