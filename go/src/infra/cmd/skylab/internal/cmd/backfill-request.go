// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/flag"
	"go.chromium.org/luci/common/logging"

	"infra/cmd/skylab/internal/site"
)

// BackfillRequest subcommand: Backfill unsuccessful results for a previous
// request.
var BackfillRequest = &subcommands.Command{
	UsageLine: `backfill-request [FLAGS...] BUILD_ID`,
	ShortDesc: "backfill unsuccessful results for a previous request",
	LongDesc: `Backfill unsuccessful results for a previous request.

This command creates a new cros_test_platform request that retries all
unsuccessful (expired, timed out, or failed) tasks from a previous build.

The backfill request uses the same parameters as the original request (model,
pool, build etc.)

This command does not wait for the build to start running.`,
	CommandRun: func() subcommands.CommandRun {
		c := &backfillRequestRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.buildID, "id", "", "Search for original build with this ID. Mutually exclusive with -tag.")
		c.Flags.Var(flag.StringSlice(&c.buildTags), "tag", "Search for original build matching given tag. May be used multiple times to provide more tags to match. Mutually exclusive with -id")
		return c
	},
}

type backfillRequestRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags

	buildID   string
	buildTags []string
}

// validateArgs ensures that the command line arguments are
func (c *backfillRequestRun) validateArgs() error {
	if c.Flags.NArg() != 0 {
		return NewUsageError(c.Flags, fmt.Sprintf("got %d positional arguments, want 0", c.Flags.NArg()))
	}
	switch {
	case c.buildID != "" && len(c.buildTags) > 0:
		return NewUsageError(c.Flags, "use only one of -id and -tag")
	case c.buildID == "" && len(c.buildTags) == 0:
		return NewUsageError(c.Flags, "must use one of -id or -tag")
	}
	return nil
}

func (c *backfillRequestRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

func (c *backfillRequestRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)

	originalBuilds, err := c.getOriginalBuilds()
	if err != nil {
		return err
	}

	switch {
	case len(originalBuilds) == 0:
		return errors.Reason("no matching build found").Err()
	case len(originalBuilds) > 1:
		y, err := c.promptForConfirmation(originalBuilds)
		if err != nil {
			return err
		}
		if !y {
			return nil
		}
	default:
	}

	var merr errors.MultiError
	for _, b := range originalBuilds {
		err := c.backfillBuild(b)
		if err != nil {
			logging.Errorf(ctx, "Failed to create backfill request for %s: %s", b, err)
		}
		merr = append(merr, err)
	}
	return merr.First()
}

func (c *backfillRequestRun) getOriginalBuilds() ([]string, error) {
	return nil, errors.Reason("not implemented").Err()
}

func (c *backfillRequestRun) promptForConfirmation(builds []string) (bool, error) {
	return false, errors.Reason("not implemented").Err()
}

func (c *backfillRequestRun) backfillBuild(original string) error {
	return errors.Reason("not implemented").Err()
}
