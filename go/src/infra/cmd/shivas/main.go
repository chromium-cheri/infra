// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/tsmon"
	"go.chromium.org/luci/common/tsmon/field"
	"go.chromium.org/luci/common/tsmon/metric"

	"go.chromium.org/infra/cmd/shivas/clilib"
	"go.chromium.org/infra/cmd/shivas/site"
	"go.chromium.org/infra/libs/cipd"
)

var (
	// shivasExitStatus is a metric to track exit status of shivas.
	shivasExitStatus = metric.NewInt(
		"chromeos/shivas/exit_code",
		"exit code for the shivas run",
		nil,
		field.String("version"),
	)
	Version string
)

func main() {
	log.SetOutput(io.Discard)
	if Version == "" {
		p, err := cipd.FindPackage("shivas", site.CipdInstalledPath)
		if err == nil {
			Version = fmt.Sprintf("cipd:%s", p.Pin.InstanceID)
		} else {
			Version = "Unknown"
		}
	}

	exit := subcommands.Run(clilib.Application(), nil)
	ctx := context.Background()

	// Attempt to initialize tsmon, update the metric if we succeed.
	if err := tsmon.InitializeFromFlags(ctx, &site.TSMonFlags); err == nil {
		shivasExitStatus.Set(ctx, int64(exit), Version)
		tsmon.Flush(ctx)
	}

	os.Exit(exit)
}
