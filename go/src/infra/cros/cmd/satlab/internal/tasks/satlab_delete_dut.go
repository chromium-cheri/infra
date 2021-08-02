// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/satlab/internal/commands"
	"infra/cros/cmd/satlab/internal/parse"
)

// DeleteDUT deletes a DUT. It takes a possibly-empty path to the service account credentials,
// the prefix for the satlab box in question, and the result of parsing the command line flags given to the
// command initially.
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
		return errors.Annotate(err, "delete dut").Err()
	}
	command := exec.Command(args[0], args[1:]...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		return errors.Annotate(
			err,
			fmt.Sprintf(
				"delete dut: running %s",
				strings.Join(args, " "),
			),
		).Err()
	}
	return nil
}
