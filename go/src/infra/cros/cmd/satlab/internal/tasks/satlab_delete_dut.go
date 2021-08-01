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

// DeleteDUT deletes a DUT.
func DeleteDUT(serviceAccountJSON string, satlab string, p *parse.CommandParseResult) error {
	if p == nil {
		return errors.New("command parse cannot be nil")
	}
	args, err := commands.CreateShivasCommand(&commands.ShivasParams{
		ServiceAccountJson: serviceAccountJSON,
		Command: &parse.CommandParseResult{
			Commands:       []string{"delete", "dut"},
			PositionalArgs: p.PositionalArgs,
		},
		PrefixPositionalArgs: map[int]string{
			0: satlab,
		},
	})
	if err != nil {
		return fmt.Errorf("DeleteDUT: %s", err)
	}
	command := exec.Command(args[0], args[1:]...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("DeleteDUT: running %s: %s", strings.Join(args, " "), err)
	}
	return nil
}
