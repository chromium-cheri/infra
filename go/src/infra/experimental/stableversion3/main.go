// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Stableversion3 is a prototype CLI that only reads from a local file and does
// not fall back to a central service.
package main

import (
	"context"
	"os"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/rand/mathrand"
	"go.chromium.org/luci/common/logging/gologger"

	"infra/experimental/stableversion3/cmds"
)

// Main is the main entrypoint for stableversion3.
func main() {
	mathrand.SeedRandomly()
	os.Exit(subcommands.Run(newApplication(), nil))
}

// NewApplication returns an application object for the stableversion3 command line tool.
func newApplication() *cli.Application {
	return &cli.Application{
		Name:  "stableversion3",
		Title: "stableversion3 prototype command line tool",
		Context: func(ctx context.Context) context.Context {
			return gologger.StdConfig.Use(ctx)
		},
		Commands: []*subcommands.Command{
			cmds.List,
		},
	}
}
