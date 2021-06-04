// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"fmt"
	"os"

	"cloud.google.com/go/bigquery"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/text"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/api/iterator"

	"infra/cros/cmd/crosgrep/internal/swarming/logging"
	"infra/cros/cmd/crosgrep/internal/swarming/queries"
)

// BrokenBy is a command that identifies the last successful task to run
// on a given device.
// TODO(gregorynisbet): change broken-by to check whether the device is currently broken
// and apply some heuristics to find guesses for the task which broke it.
var BrokenBy = &subcommands.Command{
	UsageLine: `broken-by`,
	ShortDesc: `find last successful task on DUT`,
	LongDesc:  `find last successful task on DUT.`,
	CommandRun: func() subcommands.CommandRun {
		c := &brokenByCmd{}
		c.Flags.StringVar(&c.bqProject, "bq-project", "", "BigQuery Project for use in queries, falls back to CROSGREP_BQ_PROJECT envvar")
		c.Flags.StringVar(&c.logLevel, "log-level", "", text.Doc(`
		Log level, valid options are "debug", "info", "warning", "error". Default is "info".
		`))
		c.Flags.StringVar(&c.botID, "bot-id", "", "The bot ID to search for.")
		return c
	},
}

// BrokenByCmd is the command that searches for the last successful task to run on a device.
type brokenByCmd struct {
	subcommands.CommandRunBase
	logLevel  string
	bqProject string
	botID     string
}

// GetBqProject returns the cloud project for bigquery explicitly specified on the command line
// or taken from the CROSGREP_BQ_PROJECT environment variable if no flag is provided.
func (c *brokenByCmd) getBqProject() string {
	if c.bqProject == "" {
		return os.Getenv(crosgrepBqProjectEnvvar)
	}
	return c.bqProject
}

// Run parses arguments and runs a command.
func (c *brokenByCmd) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// InnerRun is the main implementation of the broken-by command.
func (c *brokenByCmd) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	logging.SetLevel(c.logLevel)
	client, err := bigquery.NewClient(ctx, c.getBqProject())
	if err != nil {
		return errors.Annotate(err, "getting bigquery client").Err()
	}
	query := queries.MakeBrokenBy(client)
	query.Bind(ctx, &queries.BrokenByParams{
		BotID: c.botID,
		// TODO(gregorynisbet): Replace the placeholder value with a value from the command line.
		StartTime: 0,
		// TODO(gregorynisbet): Replace the placeholder value with a value from the command line.
		EndTime: 0,
	})
	it, err := query.Iterator(ctx)
	if err != nil {
		return errors.Annotate(err, "extracting values from query").Err()
	}
	for {
		var item map[string]bigquery.Value
		err := it.Next(&item)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return err
		}
		fmt.Fprintf(a.GetOut(), "%#v\n", item)
	}
	return nil
}
