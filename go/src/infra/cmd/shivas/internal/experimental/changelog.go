// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package experimental

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/bigquery"
	"github.com/maruel/subcommands"
	"google.golang.org/api/iterator"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"

	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
)

// AuditDutsCmd contains audit-duts command specification
var ChangelogCmd = &subcommands.Command{
	UsageLine: "changelog",
	ShortDesc: "list changelog for anything",
	LongDesc: `List the changelog associated with the given key
	./shivas changelog -key <dut-name> -limit 100 
	./shivas changelog -key <asset-tag> -limit 1000 
	./shivas changelog -key <asset-tag>`,
	CommandRun: func() subcommands.CommandRun {
		c := &changelogRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.key, "key", "", "a key to query")
		c.Flags.IntVar(&c.limit, "limit", 100, "limit the number of entries. 0 is for no limits")
		return c
	},
}

type changelogRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	key   string
	limit int
}

func (c *changelogRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

func (c *changelogRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) (err error) {
	ctx := cli.GetContext(a, c, env)

	if c.key == "" {
		return fmt.Errorf("Must specify a key for listing")
	}

	client, err := bigquery.NewClient(ctx, "unified-fleet-system")
	if err != nil {
		return err
	}

	logs, err := queryChangelog(ctx, client, c.key, c.limit)
	if err != nil {
		return err
	}
	utils.PrettyPrintListOfStruct(logs)
	return nil
}

// queryChangelog does a BQ query and returns the list of changelogs or error on any errors
func queryChangelog(ctx context.Context, client *bigquery.Client, key string, limit int) ([]*changelog, error) {
	query := `SELECT change_event.name AS Name, change_event.event_label AS Label,
	change_event.new_value AS NewVal, change_event.old_value AS OldVal, change_event.comment AS Comment,
	change_event.update_time AS Stamp, change_event.user_email AS Email FROM ` +
		"`unified-fleet-system.ufs.change_events` " + `WHERE change_event.name LIKE "%` + key + `%"`
	if limit != 0 {
		// Add the correct limit
		query = query + fmt.Sprintf(" LIMIT %d", limit)
	}
	q := client.Query(query)
	it, err := q.Read(ctx)
	if err != nil {
		fmt.Println(q)
		return nil, err
	}
	log := make([]*changelog, 0, limit)
	for {
		var i changelog
		err := it.Next(&i)
		if err == iterator.Done {
			break
		}
		if err != nil {
			fmt.Println(err)
		}
		log = append(log, &i)
	}
	return log, nil

}

// changelog is a row structure for changelog
type changelog struct {
	Name    string
	Label   string
	NewVal  string
	OldVal  string
	Comment string
	Email   string
	Stamp   time.Time
}
