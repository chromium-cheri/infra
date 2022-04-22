// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/grpc/metadata"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	commonFlags "infra/cmd/mallet/internal/cmd/cmdlib"
	"infra/cmd/mallet/internal/site"
	"infra/cmdsupport/cmdlib"
	kclient "infra/cros/karte/client"
	"infra/cros/recovery"
	"infra/cros/recovery/karte"
	"infra/cros/recovery/logger/metrics"
	"infra/cros/recovery/tasknames"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// LocalRecovery subcommand: Running verify/recovery against the DUT from local environment.
var LocalRecovery = &subcommands.Command{
	UsageLine: "local-recovery UNIT_NAME",
	ShortDesc: "run recovery from local env.",
	LongDesc: `Run recovery against a DUT from local environment.

For now only running in testing mode.`,
	CommandRun: func() subcommands.CommandRun {
		c := &localRecoveryRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.CommonFlags.Register(&c.Flags)
		c.envFlags.Register(&c.Flags)
		// TODO(otabek@) Add more details with instruction how to get default config as example.
		c.Flags.StringVar(&c.configFile, "config", "", "Path to the custom json config file.")
		c.Flags.StringVar(&c.logRoot, "log-root", "", "Path to the custom json config file.")
		c.Flags.StringVar(&c.devJumpHost, "dev-jump-host", "", "Jump host for SSH (Dev-only feature).")
		c.Flags.StringVar(&c.karteServer, "karte-server", "", "Use karte metric to record the action.")

		c.Flags.BoolVar(&c.onlyVerify, "only-verify", false, "Block recovery actions and run only verifiers.")
		c.Flags.BoolVar(&c.updateInventory, "update-inv", false, "Update UFS at the end execution.")
		c.Flags.BoolVar(&c.deployTask, "deploy", false, "Trigger deploy task.")
		c.Flags.BoolVar(&c.showSteps, "steps", false, "Show generated steps.")
		return c
	},
}

type localRecoveryRun struct {
	subcommands.CommandRunBase
	commonFlags.CommonFlags
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	devJumpHost     string
	logRoot         string
	configFile      string
	karteServer     string
	onlyVerify      bool
	updateInventory bool
	deployTask      bool
	showSteps       bool
}

// Run initiates execution of local recovery.
func (c *localRecoveryRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// innerRun executes internal logic of control.
func (c *localRecoveryRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	var unit string
	if len(args) > 1 {
		return errors.New("does not support more than one unit per request")
	} else if len(args) == 1 {
		unit = args[0]
	}
	if unit == "" {
		return errors.New("unit is not specified")
	}
	ctx := cli.GetContext(a, c, env)
	logLevel := logging.Info
	if c.Verbose() {
		// The logger level before create gologger.
		logLevel = logging.Debug
	}

	// React to user cancel.
	ctx, cancel := context.WithCancel(ctx)
	cs := make(chan os.Signal, 1)
	signal.Notify(cs, os.Interrupt)
	defer func() {
		signal.Stop(cs)
		cancel()
	}()
	go func() {
		select {
		case <-cs:
			cancel()
		case <-ctx.Done():
		}
	}()

	tn := tasknames.Recovery
	if c.deployTask {
		tn = tasknames.Deploy
	}

	// Created logger and log files.
	ctx, logger, err := createLogger(ctx, logLevel)
	if err != nil {
		return errors.Annotate(err, "local recovery: create http client").Err()
	}
	defer logger.Close()
	ctx = setupContextNamespace(ctx, ufsUtil.OSNamespace)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "local recovery: create http client").Err()
	}
	e := c.envFlags.Env()
	logger.Debugf("Init TLW with inventory: %s and csa: %s sources", e.UFSService, e.AdminService)
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UFSService,
		Options: site.UFSPRPCOptions,
	})
	csac := fleet.NewInventoryPRPCClient(
		&prpc.Client{
			C:       hc,
			Host:    e.AdminService,
			Options: site.DefaultPRPCOptions,
		},
	)
	access, err := recovery.NewLocalTLWAccess(ic, csac)
	if err != nil {
		return errors.Annotate(err, "local recovery: create tlw access").Err()
	}
	defer access.Close(ctx)
	// TODO(gregorynisbet): Clean up the logs, include the current timestamp, or generally
	// do something smarter than just setting the logs to "./logs".
	logRoot := c.logRoot
	if logRoot == "" {
		logRoot = "./logs"
	}

	if err := os.MkdirAll(logRoot, 0b110_110_110); err != nil {
		return errors.Annotate(err, "local recovery").Err()
	}

	var metrics metrics.Metrics
	if c.karteServer != "" {
		var err error
		authOptions, err := c.authFlags.Options()
		if err != nil {
			return errors.Annotate(err, "create action").Err()
		}
		if c.karteServer == "dev" {
			metrics, err = karte.NewMetrics(ctx, kclient.DevConfig(authOptions))
		} else if c.karteServer == "prod" {
			metrics, err = karte.NewMetrics(ctx, kclient.ProdConfig(authOptions))
		} else if c.karteServer == "local" {
			metrics, err = karte.NewMetrics(ctx, kclient.LocalConfig(authOptions))
		} else {
			metrics, err = karte.NewMetrics(ctx, kclient.EmptyConfig())
		}
		if err == nil {
			logger.Infof("internal run: metrics client successfully created.")
		} else {
			return errors.Annotate(err, "ineer run: failed to instantiate karte client of server: %q", c.karteServer).Err()
		}
	}

	in := &recovery.RunArgs{
		UnitName:              unit,
		Access:                access,
		Logger:                logger,
		EnableRecovery:        !c.onlyVerify,
		EnableUpdateInventory: c.updateInventory,
		ShowSteps:             c.showSteps,
		Metrics:               metrics,
		TaskName:              tn,
		LogRoot:               logRoot,
		DevJumpHost:           c.devJumpHost,
	}
	if c.configFile != "" {
		in.ConfigReader, err = os.Open(c.configFile)
		if err != nil {
			return errors.Annotate(err, "local recovery: open config file").Err()
		}
	}
	if err = recovery.Run(ctx, in); err != nil {
		return errors.Annotate(err, "local recovery").Err()
	}
	logger.Infof("Task on %q has completed successfully", unit)
	return nil
}

// setupContextNamespace sets namespace to the context for UFS client.
func setupContextNamespace(ctx context.Context, namespace string) context.Context {
	md := metadata.Pairs(ufsUtil.Namespace, namespace)
	return metadata.NewOutgoingContext(ctx, md)
}

// StdFormat is formatting for logger.
const StdFormat = `[%{level:.1s}%{time:2006-01-02T15:04:05:00} ` +
	` %{shortfile:20s}] %{message}`

var (
	// Example format string. Everything except the message has a custom color
	// which is dependent on the log level. Many fields have a custom output
	// formatting too, eg. the time returns the hour down to the milli second.
	format = gol.MustStringFormatter(
		//`%{color}%{time:15:04:05.000} %{shortfunc} ▶ %{level:.4s} %{id:03x}%{color:reset} %{message}`,
		`%{time:15:04:05.999} %{shortfile:.15s}	%{level:-8s}	%{message}`,
	)
)

// Create custom logger config with custom formatter.
func createLogger(ctx context.Context, stdLevel logging.Level) (newCtx context.Context, l *recoveryLogger, rErr error) {
	defer func() {
		if rErr != nil && l != nil {
			l.Close()
		}
	}()
	l = &recoveryLogger{callDepth: 2}
	// For demo purposes, create two backend for os.Stderr.
	wi, ic, err := createFile(ctx, dir, "logs.info")
	if err != nil {
		return ctx, l, errors.Annotate(err, "create logger").Err()
	}
	l.closers = append(l.closers, ic)
	wd, dc, err := createFile(ctx, dir, "logs.debug")
	if err != nil {
		return ctx, l, errors.Annotate(err, "create logger").Err()
	}
	l.closers = append(l.closers, dc)

	biFile := gol.AddModuleLevel(
		gol.NewBackendFormatter(
			gol.NewLogBackend(wi, "", 0),
			format))
	biFile.SetLevel(logging.INFO, "")

	bdFile := gol.AddModuleLevel(
		gol.NewBackendFormatter(
			gol.NewLogBackend(wd, "", 0),
			format))
	bdFile.SetLevel(logging.DEBUG, "")

	biStd := gol.AddModuleLevel(
		gol.NewBackendFormatter(
			gol.NewLogBackend(os.Stderr, "", 0),
			format))
	biStd.SetLevel(stdLevel, "")

	logCfg := gologger.LoggerConfig{Out: logFileWriter}
//   ctx = logCfg.Use(ctx)

	// Create logger and set backends.
	log := logging.MustGetLogger("")
	log.SetBackend(logging.SetBackend(biFile, bdFile, biStd))
	logconfig := gologger.LoggerConfig{Logger: log}
	ctx = logconfig.Use(ctx)
	l.log = logging.Get(ctx)
	return ctx, l
}

// recoveryLogger represents local recovery logger implementation.
type recoveryLogger struct {
	log logging.Logger
	// Logger indentation for messages.
	indentation int32
	// callDepth sets desired stack depth (code line at which logging message is reported).
	callDepth int
	// closers to manage resource closing when logging is closing.
	closers []closer
}

// Close log resources.
func (l *recoveryLogger) Close() {
	for i := len(l.closers) - 1; i >= 0; i-- {
		l.closers[i]()
	}
	closers = nil
}

// Debugf log message at Debug level.
func (l *recoveryLogger) Debugf(format string, args ...interface{}) {
	l.log.LogCall(logging.Debug, l.callDepth, l.indentString(format), args)
}

// Infof is like Debugf, but logs at Info level.
func (l *recoveryLogger) Infof(format string, args ...interface{}) {
	l.log.LogCall(logging.Info, l.callDepth, l.indentString(format), args)
}

// Warningf is like Debugf, but logs at Warning level.
func (l *recoveryLogger) Warningf(format string, args ...interface{}) {
	l.log.LogCall(logging.Warning, l.callDepth, l.indentString(format), args)
}

// Errorf is like Debug, but logs at Error level.
func (l *recoveryLogger) Errorf(format string, args ...interface{}) {
	l.log.LogCall(logging.Error, l.callDepth, l.indentString(format), args)
}

// Indent increment indentation for logger.
func (l *recoveryLogger) Indent() {
	atomic.AddInt32(&l.indentation, 1)
}

// Dedent decrement indentation for logger.
func (l *recoveryLogger) Dedent() {
	atomic.AddInt32(&l.indentation, -1)
}

// Apply indent to the string.
func (l *recoveryLogger) indentString(v string) string {
	i := atomic.LoadInt32(&l.indentation)
	if i <= 0 {
		return v
	}
	indent := strings.Repeat("  ", int(i))
	return indent + v
}

// closer is function to close some resource.
type closer func()

// createFile creates the file and provide closer to close the file.
func createFile(ctx context.Context, dir, name string) (io.Writer, closer, error) {
	n := filepath.Join(dir, name)
	var closers []closer
	c := func() {
		for i := len(closers) - 1; i >= 0; i-- {
			closers[i]()
		}
		closers = nil
	}
	f, err := os.Create(n)
	if err != nil {
		return nil, nil, err
	}
	closers = append(closers, func() {
		f.Close()
	})
	w := bufio.NewWriter(f)
	closers = append(closers, func() {
		w.Flush()
	})
	return w, c, nil
}
