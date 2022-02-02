// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/encoding/protojson"

	stableversion3pb "infra/experimental/stableversion3/api"
)

// List lists the entries that match a query given on the command line.
var List = &subcommands.Command{
	UsageLine: `list word1 word2 ...`,
	ShortDesc: `list matching keys from best match to worst match`,
	CommandRun: func() subcommands.CommandRun {
		r := &listRun{}
		return r
	},
}

// ListRun holds the non-positional arguments specific to list.
type listRun struct {
	commonBase
}

// Run is the implementation of the list command.
func (c *listRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	if err := c.innerRun(ctx, a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

// InnerRun is the implementation of the list command.
func (c *listRun) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	_, err := mergeKey(args)
	if err != nil {
		return errors.Annotate(err, "list").Err()
	}
	f, err := os.Open(c.filepath)
	if err != nil {
		return errors.Annotate(err, "list: opening config file").Err()
	}
	data, err := ioutil.ReadAll(f)
	if err != nil {
		return errors.Annotate(err, "list: reading config file").Err()
	}
	config := &stableversion3pb.Config{}
	if err := protojson.Unmarshal(data, config); err != nil {
		return errors.Annotate(err, "list: parsing config file").Err()
	}
	fmt.Fprintf(a.GetErr(), "config was parsed correctly")
	return errors.Reason("Not yet implemented").Err()
}
