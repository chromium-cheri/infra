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
	"infra/cros/cmd/crosgrep/internal/swarming/utils"
)

// CrosgrepBQProjectEnvvar is the nvironment variable to use for bigquery project.
const crosgrepBQProjectEnvvar = "CROSGREP_BQ_PROJECT"

// ListAllTasks is a command that lists some swarming tasks in a given time range.
var ListAllTasks = &subcommands.Command{
	UsageLine: `list-all-tasks`,
	ShortDesc: "List all the swarming tasks.",
	LongDesc:  "List all the swarming tasks.",
	CommandRun: func() subcommands.CommandRun {
		c := &listAllTasksCmd{}
		c.Flags.StringVar(&c.bqProject, "bq-project", "", "BigQuery Project for use in queries, falls back to CROSGREP_BQ_PROJECT envvar")
		c.Flags.StringVar(&c.logLevel, "log-level", "", text.Doc(`
		Log level, valid options are "debug", "info", "warning", "error". Default is "info".
		`))
		c.Flags.StringVar(&c.model, "model", "", "The model to search.")
		return c
	},
}

// ListAllTasksCmd is a command object that contains the values of command line arguments.
type listAllTasksCmd struct {
	subcommands.CommandRunBase
	logLevel  string
	bqProject string
	model     string
}

// GetBqProject returns the cloud project for bigquery explicitly specified on the command line
// or taken from the CROSGREP_BQ_PROJECT environment variable if no flag is provided.
func (c *listAllTasksCmd) getBqProject() string {
	if c.bqProject == "" {
		return os.Getenv(crosgrepBQProjectEnvvar)
	}
	return c.bqProject
}

// Run is the main entrypoint for the list all tasks command. It returns an exit status.
func (c listAllTasksCmd) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// InnerRun has the main logic for the list all tasks command. It returns a go-level error.
func (c *listAllTasksCmd) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	if err := logging.SetLevel(c.logLevel); err != nil {
		return err
	}
	client, err := bigquery.NewClient(ctx, c.getBqProject())
	if err != nil {
		return errors.Annotate(err, "getting bigquery client").Err()
	}
	query := queries.MakeTasksQuery(client)
	query.Bind(ctx, &queries.TasksQueryParams{
		Model:                   c.model,
		StartTime:               0,
		EndTime:                 0,
		Limit:                   0,
		BuildBucketSafetyMargin: 0,
	})
	it, err := query.Iterator(ctx)
	if err != nil {
		return errors.Annotate(err, "extracting values from query").Err()
	}
	for {
		var item utils.BQRow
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
