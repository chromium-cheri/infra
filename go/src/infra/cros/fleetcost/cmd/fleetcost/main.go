// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"os"

	"infra/cros/fleetcost/cmd/fleetcost/cli"

	"github.com/maruel/subcommands"
)

// main is the entrypoint to the fleet command line application.
func main() {
	os.Exit(subcommands.Run(cli.GetApplication(), nil))
}
