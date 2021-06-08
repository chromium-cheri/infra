// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"fmt"
	"infra/cros/cmd/crosgrep/internal/swarming"
	"os"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/api/iterator"
)

// RandTask is a command that returns a random task that ran in the past hour.
var RandTask = &subcommands.Command{
	UsageLine: `rand-task`,
	ShortDesc: "Get a random task",
	LongDesc:  "Get a random task.",
	CommandRun: func() subcommands.CommandRun {
		c := &randTaskCmd{}
		c.Flags.StringVar(&c.bqProject, "bq-project", "", "BigQuery Project for use in queries, falls back to CROSGREP_BQ_PROJECT envvar")
		c.logLevel = logging.Info
		c.Flags.Var(&c.logLevel, "log-level", text.Doc(`
		Log level, valid options are "debug", "info", "warnings", "error". Default is "info".
`))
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
		return os.Getenv(crosgrepBqProjectEnvvar)
	}
	return c.bqProject
}

// Run parses arguments and runs a command.
func (c randTaskCmd) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// InnerRun is the main implementation of the brand-task command.
func (c *randTaskCmd) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	currentTime := time.Now().Unix()
	sql, err := swarming.TemplateToString(
		swarming.TmplRandTaskQuery,
		struct {
			StartTime int64
			EndTime   int64
		}{
			-3600 + currentTime,
			1 + currentTime,
		},
	)
	if err != nil {
		return err
	}
	client, err := bigquery.NewClient(ctx, c.getBQProject())
	if err != nil {
		return err
	}
	q := client.Query(sql)
	it, err := q.Read(ctx)
	if err != nil {
		return err
	}
	var out []map[string]bigquery.Value
	for {
		var item map[string]bigquery.Value
		err := it.Next(&item)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return err
		}
		out = append(out, item)
	}
	for _, item := range out {
		fmt.Fprintf(a.GetOut(), "%#v\n", item)
	}
	return nil
}
