// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// cacheserver command is fleetware cache service tool
package main

import (
	"context"
	"os"

	"infra/cros/cmd/caching-backend/downloader/internal/downloader"

	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/rand/mathrand"
	"go.chromium.org/luci/common/logging/gologger"

	"github.com/maruel/subcommands"
)

func main() {
	mathrand.SeedRandomly()
	os.Exit(subcommands.Run(getApplication(), nil))
}

func getApplication() *cli.Application {
	return &cli.Application{
		Name:  "cacheservice",
		Title: `cacheservice command line tool`,
		Context: func(ctx context.Context) context.Context {
			return gologger.StdConfig.Use(ctx)
		},
		Commands: []*subcommands.Command{
			subcommands.CmdHelp,
			subcommands.Section("Experiments"),
			downloader.Download,
			subcommands.Section("Services"),
			downloader.ArchiveServer,
		},
	}
}
