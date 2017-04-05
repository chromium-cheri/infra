package main

import (
	"flag"
	"os"
	"os/signal"

	"golang.org/x/net/context"

	"github.com/maruel/subcommands"

	"github.com/luci/luci-go/cipd/version"
	"github.com/luci/luci-go/client/authcli"
	"github.com/luci/luci-go/common/cli"
	"github.com/luci/luci-go/common/data/rand/mathrand"
	log "github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/logging/gologger"

	"infra/libs/infraenv"
)

var logConfig = log.Config{
	Level: log.Info,
}

var authOptions = infraenv.DefaultAuthOptions()
var authFlags = &authcli.Flags{}

var application = cli.Application{
	Name:  "try-recipe",
	Title: "Launches recipes into the cloud.",
	Context: func(ctx context.Context) context.Context {
		cfg := gologger.LoggerConfig{Out: os.Stderr}
		cfg.Format = "[%{level:.1s} %{time:2006-01-02 15:04:05}] %{message}"
		ctx = cfg.Use(ctx)
		ctx = logConfig.Set(ctx)
		return handleInterruption(ctx)
	},

	Commands: []*subcommands.Command{
		subcommandIsolate,

		authcli.SubcommandLogin(authOptions, "auth-login", false),
		authcli.SubcommandLogout(authOptions, "auth-logout", false),
		authcli.SubcommandInfo(authOptions, "auth-info", false),

		subcommands.CmdHelp,
		version.SubcommandVersion,
	},
}

func handleInterruption(ctx context.Context) context.Context {
	ctx, cancel := context.WithCancel(ctx)
	signalC := make(chan os.Signal)
	signal.Notify(signalC, os.Interrupt)
	go func() {
		interrupted := false
		for range signalC {
			if interrupted {
				os.Exit(1)
			}
			interrupted = true
			cancel()
		}
	}()
	return ctx
}

func main() {
	mathrand.SeedRandomly()

	logConfig.AddFlags(flag.CommandLine)
	authFlags.Register(flag.CommandLine, authOptions)
	flag.Parse()

	os.Exit(subcommands.Run(&application, flag.Args()))
}
