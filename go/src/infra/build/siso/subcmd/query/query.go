// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package query is ninja_query subcommand to query ninja build graph.
package query

import (
	"context"
	"flag"

	"github.com/google/subcommands"
)

func Cmd() *Command {
	return &Command{}
}

type Command struct{}

func (c *Command) Name() string {
	return "query"
}

func (c *Command) Synopsis() string {
	return "query ninja build graph"
}

func (c *Command) Usage() string {
	return "query ninja build graph."
}

func (c *Command) SetFlags(flagSet *flag.FlagSet) {}

func (c *Command) Execute(ctx context.Context, flagSet *flag.FlagSet, _ ...any) subcommands.ExitStatus {
	commander := subcommands.NewCommander(flagSet, c.Name())
	commander.Register(&commandsCommand{}, "")
	commander.Register(&depsCommand{}, "")
	commander.Register(&digraphCommand{}, "advanced")
	commander.Register(&ideAnalysisCommand{}, "advanced")
	commander.Register(&inputsCommand{}, "")
	commander.Register(&ruleCommand{}, "")
	commander.Register(&targetsCommand{}, "")
	// TODO: add more subcommands?
	return commander.Execute(ctx)
}
