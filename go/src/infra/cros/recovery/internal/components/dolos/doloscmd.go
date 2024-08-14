// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package dolos is commands related to interacting with dolos, a virtual
// power source for DUT's.
package dolos

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

const (
	dolosCmd = "/usr/bin/doloscmd "
)

func RunDolosCommand(ctx context.Context, info *execs.ExecInfo, dolosSubCommand string) (string, error) {

	dolos := info.GetChromeos().GetDolos()

	run := info.NewRunner(dolos.GetHostname())
	command := dolosCmd

	if dolos == nil {
		return "", errors.Reason("dolos ufs data is missing.").Err()
	}

	if dolos.GetSerialUsb() != "" {
		command += dolosSubCommand + " --uartname " + dolos.GetSerialUsb()
	} else {
		command += dolosSubCommand + " --serial " + dolos.GetSerialCable()
	}

	output, err := run(ctx, info.GetExecTimeout(), command)
	log.Infof(ctx, "Dolos command %s returned %s ", command, output)
	return output, err
}
