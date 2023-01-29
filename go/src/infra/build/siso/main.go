// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"go.chromium.org/luci/common/system/signals"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"runtime/trace"
	"strings"

	log "github.com/golang/glog"

	// Import pprof for the side effect of registering its HTTP handlers.
	_ "net/http/pprof"
)

// Siso is an experimental build tool.

func main() {
	flag.Usage = func() {
		out := flag.CommandLine.Output()
		fmt.Fprintf(out, "Usage of %s:\n", os.Args[0])
		fmt.Fprintf(out, "global flags:\n")
		flag.PrintDefaults()
	}

	// https://golang.org/doc/diagnostics
	var goPprofAddr string
	flag.StringVar(&goPprofAddr, "go_pprof_addr", goPprofAddr, `listen address for "go tool pprof". e.g. "localhost:6060"`)
	var goTraceFile string
	flag.StringVar(&goTraceFile, "go_trace_file", goTraceFile, "capture an execution trace to be interpreted by `go tool trace`")

	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	ctx := context.Background()
	var err error

	if goPprofAddr != "" {
		// https://pkg.go.dev/net/http/pprof
		fmt.Printf("enable go pprofiler: go tool pprof http://%s/debug/pprof/{profile,heap,block}\n", goPprofAddr)
		go func() {
			log.Infof("pprof http listener: %v", http.ListenAndServe(goPprofAddr, nil))
		}()
	}
	if goTraceFile != "" {
		// https://pkg.go.dev/runtime/trace
		fmt.Printf("enable go trace in %q\n", goTraceFile)
		f, err := os.Create(goTraceFile)
		if err != nil {
			log.Fatalf("Failed to create go trace output file: %v", err)
		}
		defer func() {
			fmt.Printf("go trace: go tool trace %s\n", goTraceFile)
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

	err = sisoMain(ctx, flag.Args())

	if goPprofAddr != "" {
		fmt.Println("finished: ", err)
		fmt.Printf("pprof at http://%s/debug/pprof/\n", goPprofAddr)

		fmt.Println("Press Ctrl-C to terminate the process")
		sigch := make(chan os.Signal, 1)
		signal.Notify(sigch, signals.Interrupts()...)
		<-sigch
	}

	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		flag.Usage()
		os.Exit(2)
	}
	if err != nil {
		log.Exitf("Error: %v", err)
	}
}

func sisoMain(ctx context.Context, args []string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer signals.HandleInterrupt(cancel)()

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

	// Print build information to the log.
	buildinfo, ok := debug.ReadBuildInfo()
	log.Infof("buildinfo: path=%q ok=%t", buildinfo.Path, ok)
	if ok {
		log.Infof("main module: %s %s", moduleInfo(&buildinfo.Main), vcsInfo(buildinfo))
		if log.V(1) {
			for _, m := range buildinfo.Deps {
				log.Infof("deps module: %s", moduleInfo(m))
			}
			for _, bs := range buildinfo.Settings {
				log.Infof("build %s=%s", bs.Key, bs.Value)
			}
		}
	}

	var err error
	// TODO(b/246687010) use subcommands library
	switch args[0] {
	default:
		err = fmt.Errorf("unknown subcommand %q: %w", args[0], flag.ErrHelp)
	}
	return err
}

func moduleInfo(m *debug.Module) string {
	if m == nil {
		return "<nil>"
	}
	return fmt.Sprintf("path:%s version:%s sum:%s replace:%s", m.Path, m.Version, m.Sum, moduleInfo(m.Replace))
}

func vcsInfo(buildinfo *debug.BuildInfo) string {
	m := make(map[string]string)
	for _, bs := range buildinfo.Settings {
		if strings.HasPrefix(bs.Key, "vcs.") {
			m[bs.Key] = bs.Value
		}
	}
	return fmt.Sprintf("vcs[revision=%s time=%s modified=%s]", m["vcs.revision"], m["vcs.time"], m["vcs.modified"])
}
