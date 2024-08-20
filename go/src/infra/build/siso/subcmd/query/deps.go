// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package query

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/toolsupport/ninjautil"
)

const depsUsage = `show dependencies stored in the deps log

 $ siso query deps -C <dir> [<targets>]

print dependencies for targets stored in the deps log.

----
<target>: #deps <num> deps mtime <mtime> ([STALE|VALID])
  <deps>
  ...

----
`

// cmdDeps returns the Command for the `deps` subcommand provided by this package.
func cmdDeps() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "deps [-C <dir>] [<targets>...]",
		ShortDesc: "show dependencies stored in the deps log",
		LongDesc:  depsUsage,
		CommandRun: func() subcommands.CommandRun {
			c := &depsRun{}
			c.init()
			return c
		},
	}
}

type depsRun struct {
	subcommands.CommandRunBase

	dir         string
	fname       string
	depsLogFile string
}

func (c *depsRun) init() {
	c.Flags.StringVar(&c.dir, "C", ".", "ninja running directory to find dpes log")
	c.Flags.StringVar(&c.fname, "f", "build.ninja", "input build filename (relative to -C)")
	c.Flags.StringVar(&c.depsLogFile, "deps_log", ".siso_deps", "deps log filename (relative to -C)")
}

func (c *depsRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.run(ctx, args)
	if err != nil {
		switch {
		case errors.Is(err, flag.ErrHelp):
			fmt.Fprintf(os.Stderr, "%v\n%s\n", err, depsUsage)
		default:
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		return 1
	}
	return 0
}

func (c *depsRun) run(ctx context.Context, args []string) error {
	state := ninjautil.NewState()
	p := ninjautil.NewManifestParser(state)
	err := os.Chdir(c.dir)
	if err != nil {
		return err
	}
	depsLog, err := ninjautil.NewDepsLog(ctx, c.depsLogFile)
	if err != nil {
		return err
	}
	err = p.Load(ctx, c.fname)
	if err != nil {
		return err
	}
	nodes, err := c.targets(ctx, state, depsLog, args)
	if err != nil {
		return err
	}
	for _, node := range nodes {
		deps, depsTime, err := depsLog.Get(ctx, node.Path())
		if err != nil {
			fmt.Printf("%s: deps not found: %v\n", node.Path(), err)
			continue
		}
		state := "STALE"
		fi, err := os.Lstat(node.Path())
		if err != nil {
			clog.Errorf(ctx, "%v", err)
			// log and ignore stat error
		} else {
			mtime := fi.ModTime()
			if !mtime.After(depsTime) {
				state = "VALID"
			}
		}
		fmt.Printf("%s: #deps %d, deps mtime %d (%s)\n",
			node.Path(), len(deps), depsTime.Nanosecond(), state)
		for _, d := range deps {
			fmt.Printf("    %s\n", d)
		}
		fmt.Printf("\n")
	}
	return nil
}

func (c *depsRun) targets(ctx context.Context, state *ninjautil.State, depsLog *ninjautil.DepsLog, args []string) ([]*ninjautil.Node, error) {
	if len(args) > 0 {
		return state.Targets(args)
	}
	// for empty args, not use "defaults", but use deps log available nodes.
	return state.DepsLogNodes(ctx, depsLog), nil
}
