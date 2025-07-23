// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package commands contains the fleet console CLI.
package commands

import (
	"context"
	"fmt"
	"time"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/internal/site"
)

// UpdateAndroidMetricsCommand manually triggers a job to updates android metrics
var UpdateAndroidMetricsCommand *subcommands.Command = &subcommands.Command{
	UsageLine: "update-android-metrics [options...]",
	ShortDesc: "updates android metrics",
	LongDesc:  "recalculates the android_daily_max_devices and android_repair_metrics tables",
	CommandRun: func() subcommands.CommandRun {
		c := &updateAndroidMetricsCommand{}
		c.Init()
		return c
	},
}

type updateAndroidMetricsCommand struct {
	site.Subcommand
}

// Run is the main entrypoint to update android metrics
func (c *updateAndroidMetricsCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	fmt.Println("Acutal code change")
	ctx := cli.GetContext(a, c, env)
	err := c.innerRun(ctx, a, args, env)
	return c.Done(ctx, err)
}

func (c *updateAndroidMetricsCommand) innerRun(ctx context.Context, a subcommands.Application, _ []string, _ subcommands.Env) error {
	host, err := c.CommonFlags.Host()
	if err != nil {
		return errors.WrapIf(err, "updateAndroidMetrics")
	}
	client, err := consoleClient(ctx, host, c.AuthFlags, c.CommonFlags.HTTP(), 30*time.Minute)
	if err != nil {
		return errors.WrapIf(err, "updateAndroidMetrics")
	}

	resp, err := client.UpdateAndroidMetrics(ctx, &fleetconsolerpc.UpdateAndroidMetricsRequest{})
	if err != nil {
		return errors.WrapIf(err, "updateAndroidMetrics")
	}
	showProto(a.GetOut(), resp)
	return nil
}
