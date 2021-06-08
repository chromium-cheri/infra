// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"context"
	"fmt"
	"infra/cros/cmd/crosgrep/internal/swarming/queries"
	"os"

	"cloud.google.com/go/bigquery"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/api/iterator"
)

// RandTask is a command that returns a random task that ran in the past hour.
var RandTask = &subcommands.Command{
	UsageLine: `rand-task`,
	ShortDesc: "get a random task",
	LongDesc:  "Get a random task.",
	CommandRun: func() subcommands.CommandRun {
		c := &randTaskCmd{}
		c.Flags.StringVar(&c.bqProject, "bq-project", "", "BigQuery Project for use in queries, falls back to CROSGREP_BQ_PROJECT envvar")
		c.logLevel = logging.Info
		c.Flags.Var(&c.logLevel, "log-level", `Log level, valid options are "debug", "info", "warnings", "error". Default is "info".`)
		return c
	},
}

// RandTaskCmd is a command that returns a random task that ran in the past hour.
type randTaskCmd struct {
	subcommands.CommandRunBase
	logLevel  logging.Level
	bqProject string
}

// GetBQProject returns the cloud project for bigquery explicitly specified on the command line
// or taken from the CROSGREP_BQ_PROJECT environment variable if no flag is provided.
func (c *randTaskCmd) getBQProject() string {
	if c.bqProject == "" {
		return os.Getenv(crosgrepBQProjectEnvvar)
	}
	return c.bqProject
}

// Run parses arguments and runs a command.
func (c *randTaskCmd) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	if err := c.innerRun(ctx, a, args, env); err != nil {
		logging.Errorf(ctx, "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// InnerRun is the main implementation of the brand-task command.
func (c *randTaskCmd) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	client, err := bigquery.NewClient(ctx, c.getBQProject())
	if err != nil {
		return errors.Annotate(err, "rand-task: getting bigquery client").Err()
	}
	it, err := queries.RunRandTaskQuery(
		ctx,
		client,
		&queries.RandTaskParams{},
	)
	if err != nil {
		return errors.Annotate(err, "rand-task: get result set").Err()
	}
	for {
		var item map[string]bigquery.Value
		err := it.Next(&item)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return errors.Annotate(err, "rand-task: extracting item from result set").Err()
		}
		fmt.Fprintf(a.GetOut(), "%#v\n", item)
	}
	return nil
}
