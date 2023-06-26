// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package flags defines the command-line flags used by the siso tool.
package flags

import (
	"flag"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	log "github.com/golang/glog"

	"infra/build/siso/ui"
)

var (
	// Main options that affect the behavior of the tool.
	PrintVersion bool
	Verbose      bool
	Quiet        bool
	WorkDir      string
	BuildFile    string
	LocalJobs    int
	RemoteJobs   int
	KeepGoing    int
	LoadLimit    float64
	DryRun       bool

	// Debug options that can be toggled via "-d MODE".
	DebugMode debugMode

	// Whether and which subtool to run (-t TOOL).
	ToolName string
	ToolArgs []string

	// Warnings to print during the build.
	WarnPhonyCycle warnFlag

	// Siso-specific options.
	PprofAddr     string
	CpuProfile    string
	MemProfile    string
	BlockProfRate int
	MutexProfFrac int
	TraceFile     string

	// Options that affect the build.
	ConfigName string
	ProjectID  string // $SISO_PROJECT

	Batch      bool
	Clobber    bool
	ActionSalt string

	CacheDir         string
	LocalCacheEnable bool
	CacheEnableRead  bool
	// cacheEnableWrite bool

	ConfigRepoDir  string
	ConfigFilename string

	OutputLocalStrategy string

	DepsLogFile string
	// depsLogBucket

	FailureSummaryFile string
	OutputLogFile      string
	LocalExecLogFile   string
	MetricsJSON        string
	TraceJSON          string
	BuildPprof         string
	// uploadBuildPprof bool

	// HashFS options.
	StateFile string

	// Remote-execution options.
	ReAddress         string // $SISO_REAPI_ADDRESS
	ReInstance        string // $SISO_REAPI_INSTANCE
	ReCompressedBlob  int64
	ReCacheEnableRead bool
	// reCacheEnableWrite bool

	EnableCloudLogging bool
	// enableCPUProfiler bool
	EnableCloudProfiler      bool
	CloudProfilerServiceName string
	EnableCloudTrace         bool
	TraceThreshold           time.Duration
	TraceSpanThreshold       time.Duration
)

// RemoteExecutionEnabled returns true if all required flags for enabling
// remote execution are set.
func RemoteExecutionEnabled() bool {
	return ReAddress != "" && ReInstance != ""
}

func defaultCacheDir() string {
	d, err := os.UserCacheDir()
	if err != nil {
		log.Warningf("Failed to get user cache dir: %v", err)
		return ""
	}
	return filepath.Join(d, "siso")
}

// Returns the number of remote jobs to run in parallel, calculated using the
// same logic that we used in depot_tools/autoninja.py:
// https://chromium.googlesource.com/chromium/tools/depot_tools.git/+/54762c22175e17dce4f4eab18c5942c06e82478f/autoninja.py#166
func remoteJobLimit(numCPU int) int {
	// By default, don't run more than 80 * NumCPU concurrent remote executions in order to
	// avoid overloading the remote execution service or running out of memory.
	const defaultCoreMultiplier = 80

	coreMultiplier := defaultCoreMultiplier
	if v := os.Getenv("NINJA_CORE_MULTIPLIER"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil {
			log.Fatalf("cannot parse $NINJA_CORE_MULTIPLIER=%q as a number; %v", v, err)
		} else {
			coreMultiplier = p
		}
	}

	limit := numCPU * coreMultiplier
	if v := os.Getenv("NINJA_CORE_LIMIT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil {
			log.Fatalf("cannot parse $NINJA_CORE_LIMIT=%q as a number; %v", v, err)
		} else if limit > p {
			log.Warningf("remote execution job limit %d computed via $NINJA_CORE_MULTIPLIER would be higher than $NINJA_CORE_LIMIT; capped to %d", p, limit)
			limit = p
		}
	}

	switch runtime.GOOS {
	case "windows":
		// Running more than 1000 remote execution jobs on Windows does not improve build performance,
		// and it has been shown to cause named pipe timeouts: b/70640154 b/223211029
		if limit > 1000 {
			log.Warningf("$NINJA_CORE_LIMIT value of %d is too high for Windows; capped to 1000", limit)
			limit = 1000
		}
	case "darwin":
		// Running more than 800 remote execution jobs on macOS causes a 'Too many open files' error.
		// It would be possible to increase the limit by increasing the ulimit, but that would require
		// a change to the user's shell configuration. As it hasn't been shown to improve build performance,
		// we'll just cap the limit for now. See also: crbug.com/936864.
		if limit > 800 {
			log.Warningf("$NINJA_CORE_LIMIT value of %d is too high for macOS; capped to 800", limit)
			limit = 800
		}
	}

	return limit
}

func init() {
	// Flags that affect the behavior of Siso in general. These are identical to the flags supported by Ninja.
	flag.BoolVar(&PrintVersion, "version", false, "print siso version")
	// TODO(philwo) - glog already registers a -v flag, find a way to override it.
	//flag.BoolVar(&Verbose, "v", false, "show all command lines while building")
	flag.BoolVar(&Verbose, "verbose", false, "show all command lines while building")
	flag.BoolVar(&Quiet, "q", false, "don't show progress status, just command output")

	flag.StringVar(&WorkDir, "C", "", "change to DIR before doing anything else")
	flag.StringVar(&BuildFile, "f", "build.ninja", "specify input build file")
	flag.IntVar(&LocalJobs, "j", runtime.NumCPU(), "run N local jobs in parallel")
	flag.IntVar(&RemoteJobs, "J", remoteJobLimit(runtime.NumCPU()), "run N remote execution jobs in parallel")
	flag.IntVar(&KeepGoing, "k", 0, "keep going until N jobs fail (0 means infinity)")
	flag.Float64Var(&LoadLimit, "l", 0, "do not start new jobs if the load average is greater than N")
	flag.BoolVar(&DryRun, "n", false, "dry run (don't run commands but act like they succeeded)")

	flag.Var(&DebugMode, "d", "enable debugging (use '-d list' to list modes)")
	flag.StringVar(&ToolName, "t", "", "run a subtool (use '-t list' to list subtools)")
	var warnings string
	flag.StringVar(&warnings, "w", "", "adjust warnings (use '-w list' to list warnings)")

	// Flags that affect the behavior of the build.
	flag.StringVar(&ConfigName, "config", "", "config name passed to starlark")
	flag.StringVar(&ProjectID, "project", os.Getenv("SISO_PROJECT"), "cloud project ID. can set by $SISO_PROJECT")

	flag.BoolVar(&Batch, "batch", !ui.IsTerminal(), "batch mode. prefer thoughput over low latency for build failures.")
	flag.BoolVar(&Clobber, "clobber", false, "clobber build")
	flag.StringVar(&ActionSalt, "action_salt", "", "action salt")

	flag.StringVar(&CacheDir, "cache_dir", defaultCacheDir(), "cache directory")
	flag.BoolVar(&LocalCacheEnable, "local_cache_enable", false, "local cache enable")
	flag.BoolVar(&CacheEnableRead, "cache_enable_read", true, "cache enable read")

	flag.StringVar(&ConfigRepoDir, "config_repo_dir", "build/config/siso", "config repo directory (relative to exec root)")
	flag.StringVar(&ConfigFilename, "load", "@config//main.star", "config filename (@config// is --config_repo_dir)")
	flag.StringVar(&OutputLocalStrategy, "output_local_strategy", "full", `strategy for output_local. "full": download all outputs. "greedy": downloads most outputs except intermediate objs. "minimum": downloads as few as possible`)
	flag.StringVar(&DepsLogFile, "deps_log", ".siso_deps", "deps log filename (relative to -C)")
	flag.StringVar(&FailureSummaryFile, "failure_summary", "", "filename for failure summary (relative to -C)")
	flag.StringVar(&OutputLogFile, "output_log", "siso_output", "output log filename (relative to -C")
	flag.StringVar(&LocalExecLogFile, "localexec_log", "siso_localexec", "localexec log filename (relative to -C")
	flag.StringVar(&MetricsJSON, "metrics_json", "siso_metrics.json", "metrics JSON filename (relative to -C)")
	flag.StringVar(&TraceJSON, "trace_json", "siso_trace.json", "trace JSON filename (relative to -C)")
	flag.StringVar(&BuildPprof, "build_pprof", "siso_build.pprof", "build pprof filename (relative to -C)")

	// Flags for HashFS.
	flag.StringVar(&StateFile, "fs_state", ".siso_fs_state", "fs state filename")

	// Flags for remote execution.
	addr := os.Getenv("SISO_REAPI_ADDRESS")
	if addr == "" {
		addr = "remotebuildexecution.googleapis.com:443"
	}
	flag.StringVar(&ReAddress, "reapi_address", addr, "remote execution server address")
	instance := os.Getenv("SISO_REAPI_INSTANCE")
	if instance == "" {
		instance = "default_instance"
	}
	flag.StringVar(&ReInstance, "reapi_instance", instance, "remote execution instance name")
	flag.Int64Var(&ReCompressedBlob, "reapi_compress_blob", 1024, "use compressed blobs if server supports compressed blobs and size is bigger than this. specify 0 to disable compression.")
	flag.BoolVar(&ReCacheEnableRead, "re_cache_enable_read", true, "remote exec cache enable read")

	// Flags for tracing.
	flag.DurationVar(&TraceThreshold, "trace_threshold", 1*time.Minute, "threshold for trace record")
	flag.DurationVar(&TraceSpanThreshold, "trace_span_threshold", 100*time.Millisecond, "theshold for trace span record")

	// Flags for Cloud logging / profiling / tracing.
	flag.BoolVar(&EnableCloudLogging, "enable_cloud_logging", false, "enable cloud logging")
	flag.BoolVar(&EnableCloudProfiler, "enable_cloud_profiler", false, "enable cloud profiler")
	flag.StringVar(&CloudProfilerServiceName, "cloud_profiler_service_name", "siso", "cloud profiler service name")
	flag.BoolVar(&EnableCloudTrace, "enable_cloud_trace", false, "enable cloud trace")

	// Flags used to debug and profile Siso itself.
	flag.StringVar(&PprofAddr, "pprof_addr", "", `listen address for "go tool pprof". e.g. "localhost:6060"`)
	flag.StringVar(&CpuProfile, "cpuprofile", "", "write cpu profile to this file")
	flag.StringVar(&MemProfile, "memprofile", "", "write memory profile to this file")
	flag.IntVar(&BlockProfRate, "blockprof_rate", 0, "block profile rate")
	flag.IntVar(&MutexProfFrac, "mutexprof_frac", 0, "mutex profile fraction")
	flag.StringVar(&TraceFile, "trace", "", "go trace output for `go tool trace`")

	// If the user specifies a value for -t, we need to truncate os.Args before calling flag.Parse(),
	// because all following arguments are for the subtool, not for siso itself, and will cause flag.Parse()
	// to fail due to unrecognized flags.
	for i, arg := range os.Args {
		if arg == "-t" {
			ToolArgs = os.Args[i+2:]
			os.Args = os.Args[:i+2]
			break
		}
	}

	flag.Parse()

	// If the REAPI instance name is not fully qualified, add the project ID.
	if ProjectID != "" && !strings.HasPrefix(ReInstance, "projects/") {
		ReInstance = path.Join("projects", ProjectID, "instances", ReInstance)
	}
	// However, if the REAPI instance name is fully qualified, extract the project ID.
	if ProjectID == "" && strings.HasPrefix(ReInstance, "projects/") {
		ProjectID = strings.Split(ReInstance, "/")[1]
	}
	// If the REAPI instance name is not fully qualified and the project ID is not set,
	// then the user has not specified a project ID, and we should not use remote execution.
	if ProjectID == "" && !strings.HasPrefix(ReInstance, "projects/") {
		// Make the option invalid.
		ReInstance = ""
	}
}
