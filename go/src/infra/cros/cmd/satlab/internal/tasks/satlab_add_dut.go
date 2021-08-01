// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"infra/cros/cmd/satlab/internal/commands"
	"infra/cros/cmd/satlab/internal/parse"

	"go.chromium.org/luci/common/errors"
)

// AddDUT adds a DUT.
func AddDUT(serviceAccountJSON string, satlabPrefix string, p *parse.CommandParseResult) error {
	if p == nil {
		return errors.New("command parse cannot be nil")
	}

	// Check for the flags needed to construct or verify the DNS entry up front.
	host, ok := p.Flags["name"]
	if !ok {
		return errors.New("add dut: hostname (-name) is required")
	}
	addr, ok := p.Flags["address"]
	if !ok {
		return errors.New("add dut: address (-address) is required")
	}

	// TODO(gregorynisbet): verify that the DNS host information is correct too.

	// Add the rack if it doesn't exist.
	if err := addRackIfApplicable(serviceAccountJSON, satlabPrefix, p); err != nil {
		return errors.Annotate(err, "add rack if applicable").Err()
	}

	// Add the Asset if it doesn't exist.
	if err := addAssetIfApplicable(serviceAccountJSON, satlabPrefix, p); err != nil {
		return errors.Annotate(err, "add asset if applicable").Err()
	}

	// Add the DUT if it doesn't exist.
	if err := addDUTIfApplicable(serviceAccountJSON, satlabPrefix, host, p); err != nil {
		return errors.Annotate(err, "add dut if applicable").Err()
	}

	if err := commands.UpdateSingleDNSRecord(host, addr); err != nil {
		return errors.Annotate(err, "add dut").Err()
	}
	return nil
}

// AddAssetIfApplicable adds an asset to UFS if the asset does not already exist.
func addAssetIfApplicable(serviceAccountJSON string, satlabPrefix string, p *parse.CommandParseResult) error {
	args, err := commands.CreateShivasCommand(&commands.ShivasParams{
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
		return errors.Annotate(err, "add dut").Err()
	}

	if len(assetMsg) == 0 {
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
			return errors.Annotate(err, "add dut").Err()
		}
		command := exec.Command(args[0], args[1:]...)
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		if err := command.Run(); err != nil {
			return errors.Annotate(err, "add dut").Err()
		}
	}
	return nil
}

// AddRackIfApplicable adds a rack to UFS if the asset does not already exist.
func addRackIfApplicable(serviceAccountJSON string, satlabPrefix string, p *parse.CommandParseResult) error {
	args, err := commands.CreateShivasCommand(&commands.ShivasParams{
		ServiceAccountJson: serviceAccountJSON,
		Command: &parse.CommandParseResult{
			Commands:       []string{"get", "rack"},
			PositionalArgs: []string{p.Flags["rack"]},
		},
		DefaultDecision: commands.Reject,
		PrefixPositionalArgs: map[int]string{
			0: satlabPrefix,
		},
	})
	command := exec.Command(args[0], args[1:]...)
	command.Stderr = os.Stderr
	rackMsg, err := command.Output()
	if err != nil {
		return errors.Annotate(err, "add dut").Err()
	}

	if len(rackMsg) == 0 {
		args, err := commands.CreateShivasCommand(&commands.ShivasParams{
			ServiceAccountJson: serviceAccountJSON,
			Command: &parse.CommandParseResult{
				Commands:       []string{"add", "rack"},
				PositionalArgs: p.PositionalArgs,
				NullaryFlags:   p.NullaryFlags,
				Flags:          p.Flags,
			},
			DefaultDecision: commands.Reject,
			RetainFlag: map[string]commands.Decision{
				"namespace": commands.Keep,
			},
			PrefixFlags: map[string]string{
				"name": satlabPrefix,
			},
			InsertedFlags: map[string]string{
				"name": p.Flags["name"],
			},
		})
		if err != nil {
			return errors.Annotate(err, "add dut").Err()
		}
		command := exec.Command(args[0], args[1:]...)
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		if err := command.Run(); err != nil {
			return errors.Annotate(err, "add dut").Err()
		}
	}
	return nil
}

// AddDUTIfApplicable adds a DUT to UFS if the asset does not already exist.
func addDUTIfApplicable(serviceAccountJSON string, satlabPrefix string, host string, p *parse.CommandParseResult) error {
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
		return errors.Annotate(err, "add dut").Err()
	}
	command := exec.Command(args[0], args[1:]...)
	command.Stderr = os.Stderr
	dutMsg, err := command.Output()
	if err != nil {
		return errors.Annotate(
			err,
			fmt.Sprintf(
				"add dut: running %s",
				strings.Join(args, " "),
			),
		).Err()
	}
	if len(dutMsg) == 0 {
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
			return errors.Annotate(err, "add dut").Err()
		}
		command := exec.Command(args[0], args[1:]...)
		command.Stdout = os.Stdout
		command.Stderr = os.Stderr
		if err := command.Run(); err != nil {
			return errors.Annotate(
				err,
				fmt.Sprintf(
					"add dut: running %s",
					strings.Join(args, " "),
				),
			).Err()
		}
	}
	return nil
}
