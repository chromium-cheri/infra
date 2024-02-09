// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package ninjaquery is ninja_query subcommand to query ninja build graph.
package ninjaquery

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"

	"infra/build/siso/toolsupport/ninjautil"
)

const usage = `query ninja build graph

 $ siso ninja_query -C <dir>

`

func Cmd() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "ninja_query [-C <dir>] ...",
		ShortDesc: "query ninja build graph",
		LongDesc:  usage,
		CommandRun: func() subcommands.CommandRun {
			c := &run{}
			c.init()
			return c
		},
	}
}

type run struct {
	subcommands.CommandRunBase

	dir    string
	fname  string
	dbname string
}

func (c *run) init() {
	c.Flags.StringVar(&c.dir, "C", ".", "ninja running directory to find build.ninja")
	c.Flags.StringVar(&c.fname, "f", "build.ninja", "input build filename (relative to -C)")
	c.Flags.StringVar(&c.dbname, "dbname", ".siso_build.db", "build graph db")
}

func (c *run) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.run(ctx, args)
	if err != nil {
		switch {
		case errors.Is(err, flag.ErrHelp):
			fmt.Fprintf(os.Stderr, "%v\n%s\n", err, usage)
		default:
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		return 1
	}
	return 0
}

func (c *run) run(ctx context.Context, args []string) error {
	err := os.Chdir(c.dir)
	if err != nil {
		return err
	}
	state := ninjautil.NewState(c.dbname, nil)
	statedb, err := state.StateDB(ctx)
	if err != nil {
		return err
	}

	for _, arg := range args {
		nid, err := statedb.LookupNode(ctx, arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "lookup %q: %v\n", arg, err)
			continue
		}
		node, err := statedb.Node(ctx, nid)
		if err != nil {
			fmt.Fprintf(os.Stderr, "lookup %q -> %d: %v\n", arg, nid, err)
			continue
		}
		eid, ok := node.InEdge()
		if !ok {
			fmt.Printf("build %s: # no in-edge\n", node.Path())
			continue
		}
		inEdge, err := statedb.Edge(ctx, eid)
		if err != nil {
			fmt.Fprintf(os.Stderr, "lookup edge of %q: %v\n", arg, err)
			continue
		}
		fmt.Printf("build %s: %s\n", node.Path(), inEdge.RuleName())
		for _, in := range inEdge.Inputs() {
			node, err := statedb.Node(ctx, in)
			if err != nil {
				fmt.Fprintf(os.Stderr, "lookup input #%d: %v\n", in, err)
				continue
			}
			fmt.Printf("        %s\n", node.Path())
		}
		command := inEdge.Binding("command")
		fmt.Printf("  command=%s\n", command)
		if deps := inEdge.Binding("deps"); deps != "" {
			fmt.Printf("  deps=%s\n", deps)
		}
		if depfile := inEdge.Binding("depfile"); depfile != "" {
			fmt.Printf("  depfile=%s\n", depfile)
		}
		if pool := inEdge.PoolName(); pool != "" {
			fmt.Printf("  pool=%s\n", pool)
		}
	}
	return nil

}
