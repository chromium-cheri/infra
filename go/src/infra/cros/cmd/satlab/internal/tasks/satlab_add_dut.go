// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"errors"
	"fmt"
	"infra/cros/cmd/satlab/internal/commands"
	"infra/cros/cmd/satlab/internal/parse"
	"os"
	"os/exec"
	"strings"
)

// AddDUT adds a DUT.
func AddDUT(serviceAccountJSON string, satlabPrefix string, p *parse.CommandParseResult) error {
	if p == nil {
		return errors.New("command parse cannot be nil")
	}

	// Check for the flags needed to construct or verify the DNS entry up front.
	host, ok := p.Flags["name"]
	if !ok {
		return fmt.Errorf("add dut: hostname (-name) is required")
	}
	addr, ok := p.Flags["address"]
	if !ok {
		return fmt.Errorf("add dut: address (-address) is required")
	}

	// Check for the DUT up front and exit early if it exists.
	// TODO(gregorynisbet): verify that the DNS host information is correct too.
	args, err := commands.CreateShivasCommand(&commands.ShivasParams{
		ServiceAccountJson: serviceAccountJSON,
		Command: &parse.CommandParseResult{
			Commands:       []string{"get", "dut"},
			PositionalArgs: []string{host},
			NullaryFlags:   p.NullaryFlags,
			Flags:          p.Flags,
		},
		DefaultDecision: commands.Reject,
		RetainFlag: map[string]commands.Decision{
			"namespace": commands.Keep,
			"zone":      commands.Keep,
		},
		PrefixPositionalArgs: map[int]string{
			0: satlabPrefix,
		},
	})
	if err != nil {
		return fmt.Errorf("add dut:  %s", err)
	}

	args, err = commands.CreateShivasCommand(&commands.ShivasParams{
		ServiceAccountJson: serviceAccountJSON,
		Command: &parse.CommandParseResult{
			Commands:       []string{"get", "asset"},
			PositionalArgs: []string{p.Flags["asset"]},
			NullaryFlags: map[string]bool{
				"json": true,
			},
		},
	})
	command := exec.Command(args[0], args[1:]...)
	command.Stderr = os.Stderr
	assetMsg, err := command.Output()
	if err != nil {
		return fmt.Errorf("add dut: %s", err)
	}

	if string(assetMsg) == "" {
		// Add the asset.
		args, err := commands.CreateShivasCommand(&commands.ShivasParams{
			ServiceAccountJson: serviceAccountJSON,
			Command: &parse.CommandParseResult{
				Commands:       []string{"add", "asset"},
				PositionalArgs: p.PositionalArgs,
				NullaryFlags:   p.NullaryFlags,
				Flags:          p.Flags,
			},
			DefaultDecision: commands.Reject,
			RetainFlag: map[string]commands.Decision{
				"model": commands.Keep,
				"board": commands.Keep,
				"rack":  commands.Keep,
				"zone":  commands.Keep,
			},
			PrefixFlags: map[string]string{
				"rack": satlabPrefix,
			},
			InsertedFlags: map[string]string{
				"name": p.Flags["asset"],
				"rack": "rack",
				"type": "dut",
			},
		})
		if err != nil {
			return fmt.Errorf("add dut: %s", err)
		}
		command := exec.Command(args[0], args[1:]...)
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		if err := command.Run(); err != nil {
			return fmt.Errorf("add dut: running %s: %s", strings.Join(args, " "), err)
		}
	}

	// Add the DUT.

	command = exec.Command(args[0], args[1:]...)
	command.Stderr = os.Stderr
	dutMsg, err := command.Output()
	if err != nil {
		return fmt.Errorf("add dut: running %s: %s", strings.Join(args, " "), err)
	}

	if string(dutMsg) != "" {
		args, err := commands.CreateShivasCommand(&commands.ShivasParams{
			ServiceAccountJson: serviceAccountJSON,
			Command: &parse.CommandParseResult{
				Commands:       []string{"add", "dut"},
				PositionalArgs: p.PositionalArgs,
				NullaryFlags:   p.NullaryFlags,
				Flags:          p.Flags,
			},
			DefaultDecision: commands.Keep,
			RetainFlag: map[string]commands.Decision{
				"model":   commands.Reject,
				"board":   commands.Reject,
				"rack":    commands.Reject,
				"address": commands.Reject,
			},
			PrefixFlags: map[string]string{
				"name": satlabPrefix,
			},
		})
		if err != nil {
			return fmt.Errorf("add dut: %s", err)
		}
		command := exec.Command(args[0], args[1:]...)
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		if err := command.Run(); err != nil {
			return fmt.Errorf("add dut: running %s: %s", strings.Join(args, " "), err)
		}
	}
	if err := commands.UpdateSingleDNSRecord(host, addr); err != nil {
		return fmt.Errorf("AddDUT: %s", err)
	}
	return nil
}
