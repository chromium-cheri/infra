// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// The labpack program allows to run repair tasks for ChromeOS devices in the lab.
// For more information please read go/paris-.
// Managed by Chrome Fleet Software (go/chrome-fleet-software).

package main

import (
	"os"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/rand/mathrand"

	"infra/cros/cmd/labpack/cmd"
)

// NewApplication returns the labpack application.
func newApplication() *cli.Application {
	return &cli.Application{
		Name:  "labpack",
		Title: "Labpack repair launching program",
		Commands: []*subcommands.Command{
			cmd.Buildbucket,
			cmd.Local,
		},
	}
}

// Main is the entyrpoint to labpack.
func main() {
	mathrand.SeedRandomly()
	os.Exit(subcommands.Run(newApplication(), nil))
}
