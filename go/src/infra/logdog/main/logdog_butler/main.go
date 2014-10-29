// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime/pprof"

	"github.com/golang/glog"
	"github.com/maruel/subcommands"
	"infra/logdog/core/butler"
	"infra/logdog/core/butler/output"
	"infra/logdog/core/butler/output/metered"
	"infra/logdog/types"
	"infra/libs/lineconfig"
	buttime "infra/libs/time"
)

//
// Main configuration.
//

// Base set of flags for the application. This should be included in specialized flag structures,
// and can be populated with 'AddToFlagSet'.
type BaseConfig struct {
	Output            OutputConfigFlag
	OutputBufferCount uint
	OutputBufferBytes uint
	OutputMaxDelay    buttime.Duration

	SessionId  types.SessionId
	CpuProfile string
}

type ButlerApplication struct {
	subcommands.DefaultApplication

	Conf *BaseConfig
}

// A function that configures a Butler instance for running.
type ButlerSetupFunc func(*butler.Butler) error

func (conf *BaseConfig) AddToFlagSet(fs *flag.FlagSet) {
	conf.Output.Description = "Select and configure message output adapter."
	conf.Output.Options = []lineconfig.Option{
		lineconfig.HelpOption(&conf.Output, func() {
			os.Exit(1)
		}),
	}
	conf.Output.AddFactory(new(fileOutputFactory))
	conf.Output.AddFactory(new(nullOutputFactory))

	// Add registered conditional (build tag) options.
	for _, f := range getOutputFactories() {
		conf.Output.AddFactory(f)
	}

	// Add conf.
	fs.Var(&conf.SessionId, "session-id",
		"Specifies the Butler session ID; if omitted, one will be randomly-generated")
	fs.Var(&conf.Output, "output",
		"The output name and configuration. Specify 'help' for more information.")
	fs.UintVar(&conf.OutputBufferCount, "output_buffer_count", 0,
		"Aggregate log messages, sending when they've reached this amount.")
	fs.UintVar(&conf.OutputBufferBytes, "output_buffer_bytes", 0,
		"Aggregate log messages, sending when they exceed this many bytes.")
	fs.Var(&conf.OutputMaxDelay, "output_max_delay",
		"Send aggregated messages if they've been pooled for more than this amount of time.")
	fs.StringVar(&conf.CpuProfile,
		"cpuprofile", "", "If specified, enables CPU profiling and profiles to the specified path.")
}

func (conf *BaseConfig) outputIsMetered() bool {
	return conf.OutputBufferCount > 0 || conf.OutputBufferBytes > 0 || conf.OutputMaxDelay > 0
}

func (conf *BaseConfig) CreateOutputProvider() (output.MessageOutputProvider, error) {
	factory := conf.Output.Factory
	if factory == nil {
		glog.Infoln("No output is configured. Defaulting to 'null'.")
		factory = new(nullOutputFactory)
	}
	provider, err := factory.CreateOutputProvider(conf)
	if err != nil {
		return nil, err
	}

	// If message batching thresholds have been specified, wrap in a metered output.
	if conf.outputIsMetered() {
		if conf.OutputMaxDelay.IsZero() {
			glog.Warningln("Specifying metered output parameters without -output_max_delay could result in indefinite delay.")
		}
		provider = &metered.OutputProvider{
			Provider:  provider,
			Count:     conf.OutputBufferCount,
			Frequency: conf.OutputMaxDelay.Duration(),
			Bytes:     conf.OutputBufferBytes,
		}
	}
	return provider, nil
}

// Returns the configured session ID. If none is configured, one will be generated automatically
// and returned. If this function is called multiple times, it may return different session IDs
// based on the current configuration/generation.
func (conf *BaseConfig) GetSessionId() types.SessionId {
	if conf.SessionId != "" {
		return conf.SessionId
	}

	generate := func() types.SessionId {
		sessionId := types.SessionId(os.Getenv(EnvSessionId))
		if sessionId != "" {
			return sessionId
		}

		return GenerateSessionId()
	}

	conf.SessionId = generate()
	return conf.SessionId
}

// An execution harness that adds application-level management to a Butler run.
func (a *ButlerApplication) Main(runFunc func(b *butler.Butler) error) error {
	// Enable CPU profiling if specified
	if a.Conf.CpuProfile != "" {
		f, err := os.Create(a.Conf.CpuProfile)
		if err != nil {
			return fmt.Errorf("Failed to create CPU profile output: %v", err)
		}
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}

	sessionId := a.Conf.GetSessionId()
	glog.Infoln("Using session ID:", sessionId)

	// Create our Output
	output, err := a.Conf.CreateOutputProvider()
	if err != nil {
		return fmt.Errorf("Failed to create output: %v", err)
	}

	// Instantiate our Butler instance.
	b := butler.NewButler(output)

	// Signal handler to catch 'Control-C'. This will gracefully shutdown the butler the first time
	// a signal is received. It will die abruptly if the signal continues to be received.
	signalC := make(chan os.Signal, 1)
	signal.Notify(signalC, os.Interrupt)
	go func() {
		count := 0
		for _ = range signalC {
			count += 1
			if count == 1 {
				// First '^C'; soft-terminate
				glog.Infoln("Received Control-C (keyboard interrupt); terminating")
				b.ShutdownAndWait()
			} else {
				// Multiple '^C'; terminate immediately
				os.Exit(1)
			}
		}
	}()
	defer func() {
		signal.Stop(signalC)
		close(signalC)
	}()

	// Execute our Butler run function through the instantiated Butler.
	if err := b.Run(runFunc); err != nil {
		glog.Errorf("Butler terminated with error: %v", err)
	} else {
		glog.V(0).Infoln("Butler terminated successfully.")
	}
	return nil
}

// Main execution function. This immediately jumps to 'mainImpl' and uses its result as an exit code.
func main() {
	conf := new(BaseConfig)
	a := &ButlerApplication{
		subcommands.DefaultApplication{
			Name:  "butler",
			Title: "Log collection and streaming bootstrap.",
			Commands: []*subcommands.Command{
				subcommands.CmdHelp,
				NewSubcommandRun(conf),
				NewSubcommandStream(conf),
				NewSubcommandServe(conf),
			},
		},
		conf,
	}

	// Parse the default flag set (glog, etc.)
	flag.Parse()

	// Run our subcommand (and parse subcommand flags).
	rc := subcommands.Run(a, flag.Args())
	glog.Infoln("Terminating with return code:", rc)
	os.Exit(rc)
}
