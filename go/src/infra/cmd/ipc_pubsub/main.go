// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"os"

	"infra/cmd/ipc_pubsub/internal/cmd"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/logging/gologger"
)

func getApplication() *cli.Application {
	return &cli.Application{
		Name:  "ipc-pubsub",
		Title: "Tool for inter-process communication via pubsub",
		Context: func(ctx context.Context) context.Context {
			return gologger.StdConfig.Use(ctx)
		},
		Commands: []*subcommands.Command{
			subcommands.CmdHelp,
			cmd.CmdPublish,
			cmd.CmdSubscribe,
		},
	}
}

func main() {
	os.Exit(subcommands.Run(getApplication(), nil))
}
