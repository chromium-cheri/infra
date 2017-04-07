package main

import (
	"github.com/maruel/subcommands"
)

var subcommandIsolate = &subcommands.Command{
	// TODO(iannucci): implement
	CommandRun: func() subcommands.CommandRun {
		return &cmdIsolate{}
	},
}

type cmdIsolate struct {
	subcommands.CommandRunBase
}

func (c *cmdIsolate) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	return 0
}
