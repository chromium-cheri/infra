package main

import (
	"context"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/rand/mathrand"
	"go.chromium.org/luci/common/logging/gologger"
	// "infra/cmd/stable_version2/internal/cmd"
	"infra/cmd/stable_version2/internal/site"
	"os"
)

func getApplication() *cli.Application {
	return &cli.Application{
		Name:  "stable_version2",
		Title: "read and write stable versions",
		Context: func(ctx context.Context) context.Context {
			return gologger.StdConfig.Use(ctx)
		},
		Commands: []*subcommands.Command{
			subcommands.CmdHelp,
			// cmd.Update,
			// cmd.Version,
			subcommands.Section("Authentication"),
			authcli.SubcommandInfo(site.DefaultAuthOptions, "whoami", false),
			authcli.SubcommandLogin(site.DefaultAuthOptions, "login", false),
			authcli.SubcommandLogout(site.DefaultAuthOptions, "logout", false),
			subcommands.Section("Bulk API (Not for human use)"),
			// cmd.ReadStableVersionCommand,
			// cmd.WriteStableVersionCommand,
		},
	}
}

func main() {
	mathrand.SeedRandomly()
	os.Exit(subcommands.Run(getApplication(), nil))
}
