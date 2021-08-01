// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"infra/cros/cmd/satlab/internal/commands"
	"infra/cros/cmd/satlab/internal/parse"
)

// AllFlagMessage is a message telling the use the -all flag in order to list all
// the DUTs. The default behavior of shivas get dut is sort of confusing and takes
// a while.
const allFlagMessage = `to get all DUTs, please use "satlab get dut -all"`

// GetDUT gets information about a DUT.
func GetDUT(serviceAccountJSONPath string, satlab string, p *parse.CommandParseResult) (string, error) {
	if p == nil {
		return "", errors.New("command parse cannot be nil")
	}

	// 'shivas get dut' will list all DUTs everywhere.
	// This command takes a while to execute and gives no immediate feedback, so provide an error message to the user.
	if len(p.PositionalArgs) == 0 {
		if _, ok := p.NullaryFlags["all"]; !ok {
			fmt.Fprintf(os.Stderr, "%s\n", allFlagMessage)
			return "", errors.New(`missing -all flag`)
		}
	}

	args, err := commands.MakeShivasCommand(&commands.ShivasParams{
		ServiceAccountJson: serviceAccountJSONPath,
		Command: &parse.CommandParseResult{
			Commands:       []string{"get", "dut"},
			PositionalArgs: p.PositionalArgs,
			NullaryFlags:   p.NullaryFlags,
			Flags:          p.Flags,
		},
		DefaultDecision: commands.Keep,
		RetainFlag: map[string]commands.Decision{
			"all": commands.Reject,
		},
		PrefixPositionalArgs: map[int]string{
			0: satlab,
		},
	})
	if err != nil {
		return "", fmt.Errorf("GetDUT:  %s", err)
	}
	command := exec.Command(args[0], args[1:]...)
	command.Stderr = os.Stderr
	out, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("GetDUT: running %s: %s", strings.Join(args, " "), err)
	}
	return string(out), nil
}
