// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Siso is a Ninja-compatible build system optimized for remote execution.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	_ "net/http/pprof" // import to let pprof register its HTTP handlers
	"os"
	"os/signal"
	"runtime"
	"runtime/pprof"
	"runtime/trace"

	log "github.com/golang/glog"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/system/signals"

	"infra/build/siso/auth/cred"
	"infra/build/siso/flags"
	"infra/build/siso/subcmd/fetch"
	"infra/build/siso/subcmd/fsexport"
	"infra/build/siso/subcmd/fsimport"
	"infra/build/siso/subcmd/metricscmp"
	"infra/build/siso/subcmd/ninja"
	"infra/build/siso/subcmd/recall/recall"
	"infra/build/siso/subcmd/scandeps"
	"infra/build/siso/subcmd/version"
	"infra/build/siso/ui"
)

const versionStr = "siso v0.0.3"

func main() {
	// Wraps sisoMain() because os.Exit() doesn't wait defers.
	ctx := context.Background()
	os.Exit(sisoMain(ctx))
}

func sisoMain(ctx context.Context) int {
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), `
Usage: siso [options] [targets...]

If targets are unspecified, builds the 'default' target (see manual).

Use "siso help" to display commands.
Use "siso help [command]" for more information about a command.
Use "siso help -advanced" to display all commands.

`)
		fmt.Fprintf(flag.CommandLine.Output(), "flags of %s:\n", os.Args[0])
		flag.PrintDefaults()
	}

	// Flush the log on exit to not lose any messages.
	defer log.Flush()

	// Print a stack trace when a panic occurs.
	defer func() {
		if r := recover(); r != nil {
			const size = 64 << 10
			buf := make([]byte, size)
			buf = buf[:runtime.Stack(buf, false)]
			log.Fatalf("panic: %v\n%s", r, buf)
		}
	}()

	ctx, cancel := context.WithCancel(ctx)
	defer signals.HandleInterrupt(cancel)()

	if flags.PrintVersion {
		flags.ToolName = "version"
	}

	if flags.BlockProfRate > 0 {
		runtime.SetBlockProfileRate(flags.BlockProfRate)
	}
	if flags.MutexProfFrac > 0 {
		runtime.SetMutexProfileFraction(flags.MutexProfFrac)
	}

	// Start an HTTP server that can be used to profile Siso during runtime.
	if flags.PprofAddr != "" {
		// https://pkg.go.dev/net/http/pprof
		fmt.Fprintf(os.Stderr, "pprof is enabled, listening at http://%s/debug/pprof/\n", flags.PprofAddr)
		go func() {
			log.Infof("pprof http listener: %v", http.ListenAndServe(flags.PprofAddr, nil))
		}()
		defer func() {
			fmt.Fprintf(os.Stderr, "pprof is still listening at http://%s/debug/pprof/\n", flags.PprofAddr)
			fmt.Fprintln(os.Stderr, "Press Ctrl-C to terminate the process")
			sigch := make(chan os.Signal, 1)
			signal.Notify(sigch, signals.Interrupts()...)
			<-sigch
		}()
	}

	// Save a CPU profile to disk on exit.
	if flags.CpuProfile != "" {
		f, err := os.Create(flags.CpuProfile)
		if err != nil {
			log.Fatalf("failed to create cpuProfile file: %v", err)
		}
		err = pprof.StartCPUProfile(f)
		if err != nil {
			log.Errorf("failed to start CPU profiler: %v", err)
		}
		defer pprof.StopCPUProfile()
	}

	// Save a heap profile to disk on exit.
	if flags.MemProfile != "" {
		f, err := os.Create(flags.MemProfile)
		if err != nil {
			log.Fatalf("failed to create memProfile file: %v", err)
		}
		defer func() {
			err := pprof.WriteHeapProfile(f)
			if err != nil {
				log.Errorf("failed to write heap profile: %v", err)
			}
		}()
	}

	// Save a go trace to disk during execution.
	if flags.TraceFile != "" {
		fmt.Fprintf(os.Stderr, "enable go trace in %q\n", flags.TraceFile)
		f, err := os.Create(flags.TraceFile)
		if err != nil {
			log.Fatalf("Failed to create go trace output file: %v", err)
		}
		defer func() {
			fmt.Fprintf(os.Stderr, "go trace: go tool trace %s\n", flags.TraceFile)
			cerr := f.Close()
			if cerr != nil {
				log.Fatalf("Failed to close go trace output file: %v", cerr)
			}
		}()
		if err := trace.Start(f); err != nil {
			log.Fatalf("Failed to start go trace: %v", err)
		}
		defer trace.Stop()
	}

	// Initialize the UI and ensure we restore the state of the terminal upon exit.
	ui.Init()
	defer ui.Restore()

	var err error
	switch flags.ToolName {
	case "":
		err = ninja.Run(ctx, flag.Args())
	case "fsexport":
		err = fsexport.Run(ctx, flag.Args())
	case "fsimport":
		err = fsimport.Run(ctx, flag.Args())
	case "recall":
		err = recall.Run(ctx, flag.Args())
	case "fetch":
		err = fetch.Run(ctx, flag.Args())
	case "metricscmp":
		err = metricscmp.Run(ctx, flag.Args())
	case "scandeps":
		err = scandeps.Run(ctx, flag.Args())
	case "whoami":
		err = cred.AuthInfo(ctx)
	case "login":
		err = cred.AuthLogin(ctx)
	case "logout":
		err = cred.AuthLogout(ctx)
	case "version":
		err = version.Run(ctx, versionStr, flag.Args())
	default:
		err = fmt.Errorf("unknown tool name: %q", flags.ToolName)
	}

	if err != nil {
		if errors.Is(err, auth.ErrLoginRequired) {
			fmt.Fprintf(os.Stderr, "need to login: run `siso -t login`?\n")
		} else {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
		return 1
	}

	return 0
}
