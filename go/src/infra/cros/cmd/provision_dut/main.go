// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"os"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/logging/gologger"

	"infra/cros/cmd/provision_dut/internal/cmd"
)

func getApplication() *cli.Application {
	return &cli.Application{
		Name: "provision_dut",
		//  TODO(guocb): Support firmware provision also.
		Title: "A tool for provisioning a DUT task.",
		Context: func(ctx context.Context) context.Context {
			return gologger.StdConfig.Use(ctx)
		},
		Commands: []*subcommands.Command{
			subcommands.CmdHelp,
			cmd.CrosProvision,
		},
	}
}

func main() {
	os.Exit(subcommands.Run(getApplication(), nil))
}
