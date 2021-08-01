// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package satlab

import (
	"errors"
	"fmt"
	"strings"
)

// DeleteDUT deletes a DUT.
func DeleteDUT(serviceAccountJSON string, satlab string, p *CommandParseResult) error {
	if p == nil {
		return errors.New("command parse cannot be nil")
	}
	args, err := MakeShivasCommand(&ShivasParams{
		ServiceAccountJson: serviceAccountJSON,
		Command: &CommandParseResult{
			Command:        []string{"delete", "dut"},
			PositionalArgs: p.PositionalArgs,
		},
		PrefixPositionalArgs: map[int]string{
			0: satlab,
		},
	})
	if err != nil {
		return fmt.Errorf("DeleteDUT: %s", err)
	}
	if err := commandPreservingFDs("ioe", args).Run(); err != nil {
		return fmt.Errorf("DeleteDUT: running %s: %s", strings.Join(args, " "), err)
	}
	return nil
}
