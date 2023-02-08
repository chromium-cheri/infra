package main

import (
	"context"
	"os"

	"infra/cmd/vmlab/internal/cmd"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/logging/gologger"
)

var application = &cli.Application{
	Name:  "vmlab",
	Title: ``,
	Context: func(ctx context.Context) context.Context {
		return gologger.StdConfig.Use(ctx)
	},
	Commands: []*subcommands.Command{
		subcommands.CmdHelp,
		cmd.LeaseCmd,
	},
}

func main() {
	os.Exit(subcommands.Run(application, nil))
}
