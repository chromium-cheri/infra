// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"

	"cloud.google.com/go/logging"
	rpb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	log "github.com/golang/glog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	tspb "google.golang.org/protobuf/types/known/timestamppb"

	"infra/build/siso/execute"
	"infra/build/siso/execute/localexec"
	"infra/build/siso/execute/remoteexec"
	"infra/build/siso/hashfs"
	"infra/build/siso/o11y/clog"
	"infra/build/siso/o11y/iometrics"
	"infra/build/siso/o11y/pprof"
	"infra/build/siso/o11y/trace"
	"infra/build/siso/reapi"
	"infra/build/siso/sync/semaphore"
	"infra/build/siso/toolsupport/gccutil"
	"infra/build/siso/toolsupport/msvcutil"
	"infra/build/siso/ui"
)

// logging labels's key.
const (
	logLabelKeyID        = "id"
	logLabelKeyBacktrace = "backtrace"
)

// OutputLocalFunc is a function to determine the file should be downloaded or not.
type OutputLocalFunc func(context.Context, string) bool

// Options is builder options.
type Options struct {
	ID                 string
	Metadata           Metadata
	ProjectID          string
	Writer             io.Writer
	Path               *Path
	HashFS             *hashfs.HashFS
	REAPIClient        *reapi.Client
	RECacheEnableRead  bool
	RECacheEnableWrite bool
	ActionSalt         []byte
	SharedDepsLog      SharedDepsLog
	OutputLocal        OutputLocalFunc
	Cache              *Cache
	LocalexecLogWriter io.Writer
	MetricsJSONWriter  io.Writer
	TraceJSON          string
	Pprof              string
	// TODO(b/266518906): add exporter
	// TraceExporter      *trace.Exporter
	PprofUploader   *pprof.Uploader
	Clobber         bool
	DryRun          bool
	RebuildManifest string
}

var experiments Experiments

// Metadata is a metadata of the build process.
type Metadata struct {
	// KV is an arbitrary key-value pair in the metadata.
	KV     map[string]string
	NumCPU int
	GOOS   string
	GOARCH string
	// want to include hostname?
}

// Get returns a map of the metadata.
func (md Metadata) Get() map[string]string {
	m := make(map[string]string)
	for k, v := range md.KV {
		m[k] = v
	}
	m["numcpu"] = fmt.Sprintf("%d", md.NumCPU)
	m["goos"] = md.GOOS
	m["goarch"] = md.GOARCH
	return m
}

// Builder is a builder.
type Builder struct {
	id        string
	projectID string
	metadata  Metadata

	w        io.Writer
	progress progress

	// path system used in the build.
	path   *Path
	hashFS *hashfs.HashFS

	// arg table to intern command line args of steps.
	argTab symtab

	start time.Time
	graph Graph
	plan  *plan
	stats *stats

	stepSema *semaphore.Semaphore

	preprocSema *semaphore.Semaphore

	localSema *semaphore.Semaphore
	localExec localexec.LocalExec

	remoteSema        *semaphore.Semaphore
	remoteExec        *remoteexec.RemoteExec
	reCacheEnableRead bool
	// TODO(b/266518906): enable reCacheEnableWrite option for read-only client.
	// reCacheEnableWrite bool
	reCacheEnableWrite bool
	reapiclient        *reapi.Client

	actionSalt []byte

	sharedDepsLog SharedDepsLog

	outputLocal OutputLocalFunc

	cacheSema *semaphore.Semaphore
	cache     *Cache

	localexecLogWriter io.Writer
	metricsJSONWriter  io.Writer

	// TODO(b/266518906): add exporter
	// traceExporter      *trace.Exporter
	traceEvents *traceEvents

	traceStats    *traceStats
	tracePprof    *tracePprof
	pprofUploader *pprof.Uploader

	clobber         bool
	dryRun          bool
	rebuildManifest string
}

// New creates new builder.
func New(ctx context.Context, graph Graph, opts Options) (*Builder, error) {
	logger := clog.FromContext(ctx)
	if logger != nil {
		logger.Formatter = logFormat
	}
	w := opts.Writer
	if w == nil {
		w = io.Discard
	}
	lelw := opts.LocalexecLogWriter
	if lelw == nil {
		lelw = io.Discard
	}
	mw := opts.MetricsJSONWriter
	if mw == nil {
		mw = io.Discard
	}

	if err := opts.Path.Check(); err != nil {
		return nil, err
	}
	if opts.HashFS == nil {
		return nil, fmt.Errorf("hash fs must be set")
	}
	// le := localexec.DefaultExec
	var le localexec.LocalExec
	var re *remoteexec.RemoteExec
	if opts.REAPIClient != nil {
		logger.Infof("enable remote exec")
		re = remoteexec.New(ctx, opts.REAPIClient)
	} else {
		logger.Infof("disable remote exec")
	}
	experiments.ShowOnce()
	numCPU := runtime.NumCPU()
	stepLimit := 1024 * numCPU
	localLimit := numCPU
	remoteLimit := 40 * numCPU
	// on many cores machine, it would hit default max thread limit = 10000
	// usually, it would require 1/3 threads of stepLimit (cache miss case?)
	maxThreads := stepLimit / 3
	if maxThreads > 10000 {
		debug.SetMaxThreads(maxThreads)
	} else {
		maxThreads = 10000
	}
	logger.Infof("numcpu=%d threads:%d - step limit=%d local limit=%d remote limit=%d",
		numCPU, maxThreads, stepLimit, localLimit, remoteLimit)
	logger.Infof("tool_invocation_id: %s", opts.ID)

	return &Builder{
		id:        opts.ID,
		projectID: opts.ProjectID,
		metadata:  opts.Metadata,
		w:         w,

		path:              opts.Path,
		hashFS:            opts.HashFS,
		graph:             graph,
		stepSema:          semaphore.New("step", stepLimit),
		preprocSema:       semaphore.New("preproc", stepLimit),
		localSema:         semaphore.New("localexec", localLimit),
		localExec:         le,
		remoteSema:        semaphore.New("remoteexec", remoteLimit),
		remoteExec:        re,
		reCacheEnableRead: opts.RECacheEnableRead,
		// reCacheEnableWrite: opts.RECacheEnableWrite,
		actionSalt:         opts.ActionSalt,
		reapiclient:        opts.REAPIClient,
		sharedDepsLog:      opts.SharedDepsLog,
		outputLocal:        opts.OutputLocal,
		cacheSema:          semaphore.New("cache", stepLimit),
		cache:              opts.Cache,
		localexecLogWriter: lelw,
		metricsJSONWriter:  mw,
		// traceExporter:      opts.TraceExporter,
		traceEvents:     newTraceEvents(opts.TraceJSON, opts.Metadata),
		traceStats:      newTraceStats(),
		tracePprof:      newTracePprof(opts.Pprof),
		pprofUploader:   opts.PprofUploader,
		clobber:         opts.Clobber,
		dryRun:          opts.DryRun,
		rebuildManifest: opts.RebuildManifest,
	}, nil
}

// Closes closes the builder.
func (b *Builder) Close(ctx context.Context) error {
	if b.dryRun {
		return nil
	}
	return b.hashFS.Close(ctx)
}

// Stats returns stats of the builder.
func (b *Builder) Stats() Stats {
	return b.stats.stats()
}

// TraceStats returns trace stats of the builder.
func (b *Builder) TraceStats() []*TraceStat {
	return b.traceStats.get()
}

// ErrManifestModified is an error to indicate that manifest is modified.
var ErrManifestModified = errors.New("manifest modified")

type numBytes int64

var bytesUnit = map[int64]string{
	1 << 10: "KiB",
	1 << 20: "MiB",
	1 << 30: "GiB",
	1 << 40: "TiB",
}

func (b numBytes) String() string {
	var n []int64
	for k := range bytesUnit {
		n = append(n, k)
	}
	sort.Slice(n, func(i, j int) bool {
		return n[i] > n[j]
	})
	i := int64(b)
	for _, k := range n {
		if i >= k {
			return fmt.Sprintf("%.02f%s", float64(i)/float64(k), bytesUnit[k])
		}
	}
	return fmt.Sprintf("%dB", i)
}

// Build builds args with the name.
func (b *Builder) Build(ctx context.Context, name string, args ...string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			clog.Errorf(ctx, "panic in build: %v", r)
			if err == nil {
				err = fmt.Errorf("panic in build: %v", r)
			}
		}
		clog.Infof(ctx, "build %v", err)
	}()
	started := time.Now()
	// scheduling
	// TODO: run asynchronously?
	schedOpts := schedulerOption{
		Writer: b.w,
		Path:   b.path,
		HashFS: b.hashFS,
		// EnableTrace: b.traceExporter != nil,
	}
	sched := newScheduler(ctx, schedOpts)
	err = schedule(ctx, sched, b.graph, args...)
	if err != nil {
		return err
	}
	b.plan = sched.plan
	b.stats = sched.stats

	stat := b.Stats()
	if stat.Total == 0 {
		return fmt.Errorf("nothing to build for %q", args)
	}
	ui.PrintLines("\n", fmt.Sprintf("%s %d\n", name, stat.Total), "")
	var mftime time.Time
	if b.rebuildManifest != "" {
		fi, err := b.hashFS.Stat(ctx, b.path.ExecRoot, filepath.Join(b.path.Dir, b.rebuildManifest))
		if err == nil {
			mftime = fi.ModTime()
			clog.Infof(ctx, "manifest %s: %s", b.rebuildManifest, mftime)
		}
	}
	defer func() {
		stat = b.Stats()
		if b.rebuildManifest != "" {
			fi, mferr := b.hashFS.Stat(ctx, b.path.ExecRoot, filepath.Join(b.path.Dir, b.rebuildManifest))
			if mferr != nil {
				clog.Warningf(ctx, "failed to stat %s: %v", b.rebuildManifest, err)
				return
			}
			clog.Infof(ctx, "rebuild manifest %#v %s: %s->%s: %s", stat, b.rebuildManifest, mftime, fi.ModTime(), time.Since(started))
			if fi.ModTime().After(mftime) || stat.Done != stat.Skipped {
				ui.PrintLines(fmt.Sprintf("updated %s\n", time.Since(started)))
				err = ErrManifestModified
				return
			}
			return
		}
		clog.Infof(ctx, "build %s: %v", time.Since(started), err)
		restat := b.reapiclient.IOMetrics().Stats()
		ui.PrintLines(
			fmt.Sprintf("run:%d+%d pure:%d fastDeps:%d+%d cache:%d fallback:%d skip:%d\n",
				stat.Local, stat.Remote, stat.Pure, stat.FastDepsSuccess, stat.FastDepsFailed, stat.CacheHit, stat.LocalFallback, stat.Skipped) +
				fmt.Sprintf("reapi: ops: %d(err:%d) / r:%d(err:%d) %s / w:%d(err:%d) %s\n",
					restat.Ops, restat.OpsErrs,
					restat.ROps, restat.RErrs, numBytes(restat.RBytes),
					restat.WOps, restat.WErrs, numBytes(restat.WBytes)) +
				fmt.Sprintf("total:%d in %s: %v\n",
					stat.Total, time.Since(started), err))
	}()
	semas := []*semaphore.Semaphore{
		b.stepSema,
		b.localSema,
		b.remoteSema,
		b.cacheSema,
		b.cache.sema,
		gccutil.Semaphore,
		hashfs.FlushSemaphore,
		msvcutil.Semaphore,
		remoteexec.Semaphore,
	}
	b.traceEvents.Start(ctx, semas, []*iometrics.IOMetrics{
		b.hashFS.IOMetrics,
		b.reapiclient.IOMetrics(),
	})
	defer b.traceEvents.Close(ctx)
	b.tracePprof.SetMetadata(b.metadata)
	b.pprofUploader.SetMetadata(ctx, b.metadata.Get())
	defer func(ctx context.Context) {
		perr := b.tracePprof.Close(ctx)
		if perr != nil {
			clog.Warningf(ctx, "pprof close: %v", perr)
		}
		if b.pprofUploader != nil {
			perr := b.pprofUploader.Upload(ctx, b.tracePprof.p)
			if perr != nil {
				clog.Warningf(ctx, "upload pprof: %v", perr)
			} else {
				clog.Infof(ctx, "uploaded pprof")
			}
		} else {
			clog.Infof(ctx, "no pprof uploader")
		}

	}(ctx)
	b.start = time.Now()
	pstat := b.plan.stats()
	b.progress.report("[%d+%d] build start", pstat.npendings, pstat.nready)
	clog.Infof(ctx, "build pendings=%d ready=%d", pstat.npendings, pstat.nready)
	b.progress.start(ctx, b)
	defer b.progress.stop(ctx)
	var wg sync.WaitGroup
	errch := make(chan error, 1000)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
loop:
	for {
		t := time.Now()
		ctx, done, err := b.stepSema.WaitAcquire(ctx)
		if err != nil {
			clog.Warningf(ctx, "wait acquire: %v", err)
			cancel()
			return err
		}
		dur := time.Since(t)
		if dur > 1*time.Millisecond {
			clog.Infof(ctx, "step sema wait %s", dur)
		}

		var step *Step
		var ok bool
		select {
		case step, ok = <-b.plan.q:
			if !ok {
				clog.Infof(ctx, "q is closed")
				done()
				break loop
			}
		case err := <-errch:
			clog.Infof(ctx, "err from errch: %v", err)
			done()
			cancel()
			return err
		case <-ctx.Done():
			clog.Infof(ctx, "context done")
			done()
			cancel()
			b.plan.dump(ctx)
			return ctx.Err()
		}
		b.plan.pushReady()
		wg.Add(1)
		go func(step *Step) {
			defer wg.Done()
			defer done()
			stepStart := time.Now()
			tc := trace.New(ctx, step.def.String())
			ctx := trace.NewContext(ctx, tc)
			spanName := stepSpanName(step.def)
			ctx, span := trace.NewSpan(ctx, "step:"+spanName)
			traceID, spanID := span.ID(b.projectID)
			sctx := clog.NewSpan(ctx, traceID, spanID, map[string]string{
				logLabelKeyID: step.def.String(),
			})
			logger := clog.FromContext(sctx)
			if logger.Formatter == nil {
				logger.Formatter = logFormat
			}
			logEntry := logger.Entry(logging.Info, step.def.Binding("description"))
			logEntry.Labels = map[string]string{
				"command":     step.def.Binding("command"),
				"description": step.def.Binding("description"),
				"action":      step.def.ActionName(),
				"span_name":   spanName,
				"output0":     step.def.Outputs()[0],
			}
			logger.Log(logEntry)
			step.metrics.BuildID = b.id
			step.metrics.StepID = step.def.String()
			step.metrics.Action = step.def.ActionName()
			step.metrics.Output = step.def.Outputs()[0]
			step.metrics.PrevStepID = step.prevStepID
			step.metrics.PrevStepOut = step.prevStepOut
			step.metrics.Ready = IntervalMetric(step.readyTime.Sub(started))
			step.metrics.Start = IntervalMetric(stepStart.Sub(step.readyTime))

			span.SetAttr("ready_time", time.Since(step.readyTime).Milliseconds())
			span.SetAttr("prev", step.prevStepID)
			span.SetAttr("prev_out", step.prevStepOut)
			span.SetAttr("queue_time", time.Since(step.queueTime).Milliseconds())
			span.SetAttr("queue_size", step.queueSize)
			span.SetAttr("build_id", b.id)
			span.SetAttr("id", step.def.String())
			span.SetAttr("command", step.def.Binding("command"))
			span.SetAttr("description", step.def.Binding("description"))
			span.SetAttr("action", step.def.ActionName())
			span.SetAttr("span_name", spanName)
			span.SetAttr("output0", step.def.Outputs()[0])
			if next := step.def.Next(); next != nil {
				span.SetAttr("next_id", step.def.Next().String())
			}
			span.SetAttr("backtraces", stepBacktraces(step))
			err := b.runStep(sctx, step)
			span.Close(nil)
			duration := time.Since(stepStart)
			stepLogEntry(sctx, logger, step, duration, err)

			if !step.def.IsPhony() && !step.metrics.skip {
				// $ cat siso_metrcis.json |
				//     jq --slurp 'sort_by(.duration)|reverse'
				//
				//     jq --slurp 'sort_by(.duration) | reverse | .[] | select(.cached==false)'
				step.metrics.Duration = IntervalMetric(duration)
				step.metrics.Err = err != nil
				mb, err := json.Marshal(step.metrics)
				if err != nil {
					clog.Warningf(ctx, "metrics marshal err: %v", err)
				} else {
					fmt.Fprintf(b.metricsJSONWriter, "%s\n", mb)
				}
			}

			select {
			case <-ctx.Done():
				return
			default:
			}
			b.traceEvents.Add(ctx, tc)
			b.traceStats.update(ctx, tc)
			// b.traceExporter.Export(ctx, tc)
			b.tracePprof.Add(ctx, tc)
			tc = nil
			step.cmd = nil
			if err != nil {
				select {
				case <-ctx.Done():
				case errch <- err:
				default:
					clog.Warningf(ctx, "failed to send err channel: %v", err)
				}
			}
		}(step)
	}
	clog.Infof(ctx, "all pendings becomes ready")
	wg.Wait()
	close(errch)
	err = <-errch
	b.progress.step(ctx, b, nil, fmt.Sprintf("build finished: %v\n", err))
	return err
}

func stepLogEntry(ctx context.Context, logger *clog.Logger, step *Step, duration time.Duration, err error) {
	httpStatus := http.StatusOK
	logEntry := logger.Entry(logging.Info, fmt.Sprintf("%s -> %v", step.def.Binding("description"), err))
	if isCanceled(ctx, err) {
		logEntry.Severity = logging.Warning
		// go/http-canonical-mapping
		httpStatus = 499 // Client closed request
	} else if err != nil {
		logEntry.Severity = logging.Error
		httpStatus = http.StatusBadRequest
	}
	logEntry.HTTPRequest = &logging.HTTPRequest{
		Request: &http.Request{
			Method: http.MethodPost,
			URL: &url.URL{
				Path: path.Join("/step", step.def.ActionName(), filepath.ToSlash(step.def.Outputs()[0])),
			},
		},
		Status: httpStatus,
		// RequestSize
		// ResponseSize
		Latency: duration,
		// CacheHit
	}
	logger.Log(logEntry)
}

func isCanceled(ctx context.Context, err error) bool {
	if errors.Is(err, context.Canceled) {
		return true
	}
	st, ok := status.FromError(err)
	if ok {
		if st.Code() == codes.Canceled {
			return true
		}
	}
	select {
	case <-ctx.Done():
		return true
	default:
	}
	return false
}

func (b *Builder) handleStep(ctx context.Context, step *Step) error {
	ctx, span := trace.NewSpan(ctx, "handle-step")
	defer span.Close(nil)
	return step.def.Handle(ctx, step.cmd)
}

func (b *Builder) runStep(ctx context.Context, step *Step) (err error) {
	defer func() {
		if r := recover(); r != nil {
			const size = 64 << 10
			buf := make([]byte, size)
			buf = buf[:runtime.Stack(buf, false)]
			clog.Errorf(ctx, "runStep panic %v\nstep.cmd: %p\n%s", r, step.cmd, buf)
			err = fmt.Errorf("panic: %v", r)
		}
	}()

	if log.V(1) {
		clog.Infof(ctx, "run step %s", step)
	}
	// defer some initialization after mtimeCheck?
	if step.def.IsPhony() {
		if log.V(1) {
			clog.Infof(ctx, "step phony %s", step)
		}
		return b.phonyDone(ctx, step)
	}

	step.init(ctx, b)
	ctx, span := trace.NewSpan(ctx, "run-step")
	defer span.Close(nil)

	skip, err := b.mtimeCheck(ctx, step)
	if err != nil {
		return err
	}
	if skip {
		step.metrics.skip = true
		return b.done(ctx, step)
	}

	if b.dryRun {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		fmt.Printf("%s\n", step.cmd.Command())
		return b.done(ctx, step)
	}

	b.started(ctx, step)
	defer b.finished(ctx, step)
	// expand before mtime check.
	// i.e. ninja should have correct dependencies.
	// expand inputs here to get action inputs, not fixing dependencies.
	depsExpandInputs(ctx, b, step)
	err = b.handleStep(ctx, step)
	if err != nil {
		if !experiments.Enabled("keep-going-handle-error", "handle %s failed: %v", step, err) {
			b.failedToRun(ctx, step.cmd, err)
			return fmt.Errorf("failed to run handler for %s: %w", step, err)
		}
	} else if step.cmd.ActionResult() != nil {
		// store handler generated outputs to local disk.
		// do we want to upload to CAS, or store in fs_state?
		clog.Infof(ctx, "outputs[handler] %d", len(step.cmd.Outputs))
		err = b.hashFS.Flush(ctx, step.cmd.ExecRoot, step.cmd.Outputs)
		if err == nil {
			return b.done(ctx, step)
		}
		clog.Warningf(ctx, "handle step failure: %v", err)
	}

	b.setupRSP(ctx, step)
	defer func() {
		if err != nil && !errors.Is(err, context.Canceled) {
			clog.Warningf(ctx, "failed to exec %v: preserve rsp=%s", err, step.cmd.RSPFile)
			return
		}
		b.teardownRSP(ctx, step)
	}()

	if fastStep, ok := fastDepsCmd(ctx, b, step); ok {
		// allow local run if remote exec is not set.
		// i.e. don't run local fallback due to remote exec failure
		// because it might be bad fast-deps.
		fctx, fastSpan := trace.NewSpan(ctx, "fast-deps-run")
		err := b.runCmd(fctx, fastStep, b.remoteExec == nil)
		fastSpan.Close(nil)
		if err == nil {
			b.stats.fastDepsSuccess(ctx)
			step.metrics = fastStep.metrics
			step.metrics.DepsLog = true
			stdout := fastStep.cmd.Stdout()
			stderr := fastStep.cmd.Stderr()
			clog.Infof(ctx, "fast done err=%v", err)
			if (len(stdout) > 0 || len(stderr) > 0) && experiments.Enabled("fail-on-stdouterr", "step %s emit stdout=%d stderr=%d", step, len(stdout), len(stderr)) {
				b.failedToRun(ctx, step.cmd, err)
				return fmt.Errorf("%s emit stdout/stderr", step)
			}
			os.Stdout.Write(stdout)
			os.Stderr.Write(stderr)
			return b.done(ctx, fastStep)
		}
		if errors.Is(err, context.Canceled) {
			return err
		}
		if errors.Is(err, reapi.ErrBadPlatformContainerImage) {
			// RBE returns permission denied when
			// platform container image are not available
			// on RBE worker.
			b.failedToRun(ctx, step.cmd, err)
			return err
		}
		b.stats.fastDepsFailed(ctx, err)
		if experiments.Enabled("no-fast-deps-fallback", "fast-deps %s failed", step) {
			return fmt.Errorf("fast-deps failed: %w", err)
		}
	}
	step.SetPhase(stepPreproc)
	err = b.preprocSema.Do(ctx, func(ctx context.Context) error {
		b.stats.preprocStart(ctx)
		preprocCmd(ctx, b, step)
		b.stats.preprocEnd(ctx)
		return nil
	})
	if err != nil {
		return fmt.Errorf("preproc failed: %w", err)
	}
	err = b.runCmd(ctx, step, true)
	stdout := step.cmd.Stdout()
	stderr := step.cmd.Stderr()
	clog.Infof(ctx, "done err=%v", err)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			b.failedToRun(ctx, step.cmd, err)
		}
		return err
	}
	if (len(stdout) > 0 || len(stderr) > 0) && experiments.Enabled("fail-on-stdouterr", "step %s emit stdout=%d stderr=%d", step, len(stdout), len(stderr)) {
		b.failedToRun(ctx, step.cmd, err)
		return fmt.Errorf("%s emit stdout/stderr", step)
	}
	return b.done(ctx, step)
}

var errMissingInputs = errors.New("missing inputs")

func (b *Builder) mtimeCheck(ctx context.Context, step *Step) (bool, error) {
	ctx, span := trace.NewSpan(ctx, "mtime-check")
	defer span.Close(nil)

	out0, outmtime, cmdhash := outputMtime(ctx, b, step.cmd)
	lastIn, inmtime, err := inputMtime(ctx, b, step.cmd)
	if errors.Is(err, errMissingInputs) {
		// missing inputs in deps file? maybe need to rebuild.
		clog.Infof(ctx, "need: missing inputs")
		span.SetAttr("run-reason", "missing-inputs")
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if b.clobber {
		clog.Infof(ctx, "need: clobber")
		span.SetAttr("run-reason", "clobber")
		return false, nil
	} else if outmtime.IsZero() {
		clog.Infof(ctx, "need: output doesn't exist")
		span.SetAttr("run-reason", "no-output")
		return false, nil
	} else if inmtime.After(outmtime) {
		clog.Infof(ctx, "need: in:%s > out:%s %s: in:%s out:%s", lastIn, out0, inmtime.Sub(outmtime), inmtime, outmtime)
		span.SetAttr("run-reason", "dirty")
		return false, nil
	} else if len(cmdhash) > 0 && !bytes.Equal(cmdhash, step.cmd.CmdHash) {
		// to avoid regenerate manifest, skip if cmdhash was empty?
		clog.Infof(ctx, "need: cmdhash differ %q -> %q", hex.EncodeToString(cmdhash), hex.EncodeToString(step.cmd.CmdHash))
		span.SetAttr("run-reason", "cmdhash-update")
		return false, nil
	}
	clog.Infof(ctx, "skip: in:%s < out:%s %s", lastIn, out0, outmtime.Sub(inmtime))
	span.SetAttr("skip", true)
	if b.stats.skipped(ctx)%100 == 0 {
		b.skipped(ctx, step)
	}
	return true, nil
}

func (b *Builder) setupRSP(ctx context.Context, step *Step) {
	ctx, span := trace.NewSpan(ctx, "setup-rsp")
	defer span.Close(nil)
	rsp := step.cmd.RSPFile
	if rsp == "" {
		return
	}
	content := step.cmd.RSPFileContent
	if log.V(1) {
		clog.Infof(ctx, "create rsp %q=%q", rsp, content)
	}
	err := b.hashFS.WriteFile(ctx, step.cmd.ExecRoot, rsp, content, false, time.Now(), nil)
	if err != nil {
		clog.Errorf(ctx, "Failed to create rsp %s: %v", rsp, err)
	}
}

func (b *Builder) teardownRSP(ctx context.Context, step *Step) {
	rsp := step.cmd.RSPFile
	if rsp == "" {
		return
	}
	if log.V(1) {
		clog.Infof(ctx, "remove rsp %q", rsp)
	}
	err := b.hashFS.Remove(ctx, step.cmd.ExecRoot, rsp)
	if err != nil {
		clog.Warningf(ctx, "failed to remove %s: %v", rsp, err)
	}
	// remove local file if it is used on local?
	err = os.Remove(filepath.Join(step.cmd.ExecRoot, rsp))
	if err != nil {
		clog.Warningf(ctx, "failed to remove %s: %v", rsp, err)
	}
}

func dedupInputs(ctx context.Context, cmd *execute.Cmd) {
	//  need to dedup input with different case in intermediate dir on win and mac?
	caseInsensitive := cmd.Platform["OSFamily"] == "Windows"
	m := make(map[string]string)
	inputs := make([]string, 0, len(cmd.Inputs))
	for _, input := range cmd.Inputs {
		key := input
		if caseInsensitive {
			key = strings.ToLower(input)
		}
		if s, found := m[key]; found {
			if log.V(1) {
				clog.Infof(ctx, "dedup input %s (%s)", input, s)
			}
			continue
		}
		m[key] = input
		inputs = append(inputs, input)
	}
	cmd.Inputs = make([]string, len(inputs))
	copy(cmd.Inputs, inputs)
}

func (b *Builder) runCmd(ctx context.Context, step *Step, allowLocalFallback bool) error {
	dedupInputs(ctx, step.cmd)
	if b.cache != nil && step.cmd.Pure && b.reCacheEnableRead {
		err := b.cacheSema.Do(ctx, func(ctx context.Context) error {
			start := time.Now()
			err := b.cache.GetActionResult(ctx, step.cmd)
			if err != nil {
				return err
			}
			err = b.outputs(ctx, step)
			if err != nil {
				return err
			}
			b.stats.cacheHit(ctx)
			b.cacheHit(ctx, step)
			step.metrics.Cached = true
			step.metrics.RunTime = IntervalMetric(time.Since(start))
			step.metrics.done(ctx, step)
			// need to update deps for cache hit for deps=gcc, msvc.
			// even if cache hit, deps should be updated with gcc depsfile,
			// or with msvc showIncludes outputs.
			err = b.updateDeps(ctx, step)
			if err != nil {
				clog.Warningf(ctx, "failed to update deps %s: %v", step, err)
			}
			return nil
		})
		if err == nil {
			return nil
		}
		clog.Infof(ctx, "cmd cache miss: %v", err)
	}
	err := b.run(ctx, step, allowLocalFallback)
	if err != nil {
		if !allowLocalFallback {
			clog.Warningf(ctx, "step fail->!localFallback")
			return fmt.Errorf("run for %s [no allowLocalFallback]: %w", step, err)
		}
		return fmt.Errorf("run for %s: %w", step, err)
	}
	// TODO(b/266518906): enable reCacheEnableWrite option for read-only client.
	return b.outputs(ctx, step)
}

func outputMtime(ctx context.Context, b *Builder, cmd *execute.Cmd) (string, time.Time, []byte) {
	var oerr error
	var outmtime time.Time
	var outcmdhash []byte
	out0 := ""
	for i, out := range cmd.Outputs {
		fi, err := b.hashFS.Stat(ctx, b.path.ExecRoot, out)
		if err != nil {
			if oerr == nil {
				out0 = out
				oerr = err
			}
			continue
		}
		if log.V(1) {
			clog.Infof(ctx, "out-cmdhash %d:%s %s", i, out, hex.EncodeToString(fi.CmdHash()))
		}
		if i == 0 {
			outcmdhash = fi.CmdHash()
		}
		if !bytes.Equal(outcmdhash, fi.CmdHash()) {
			if log.V(1) {
				clog.Infof(ctx, "out-cmdhash differ %s %s->%s", out, hex.EncodeToString(outcmdhash), hex.EncodeToString(fi.CmdHash()))
			}
			outcmdhash = nil
		}
		if outmtime.IsZero() {
			outmtime = fi.ModTime()
			out0 = out
			continue
		}
		if outmtime.After(fi.ModTime()) {
			outmtime = fi.ModTime()
			out0 = out
		}
	}
	if oerr != nil {
		outmtime = time.Time{}
	}
	return out0, outmtime, outcmdhash
}

func inputMtime(ctx context.Context, b *Builder, cmd *execute.Cmd) (string, time.Time, error) {
	var inmtime time.Time
	lastIn := ""
	for _, in := range cmd.Inputs {
		fi, err := b.hashFS.Stat(ctx, b.path.ExecRoot, in)
		if err != nil {
			clog.Warningf(ctx, "missing input %s: %v", in, err)
			return "", inmtime, fmt.Errorf("%w %s for %s: %v", errMissingInputs, cmd, in, err)
		}
		if inmtime.Before(fi.ModTime()) {
			inmtime = fi.ModTime()
			lastIn = in
		}
	}
	return lastIn, inmtime, nil
}

func (b *Builder) run(ctx context.Context, step *Step, allowLocalFallback bool) error {
	ctx, span := trace.NewSpan(ctx, "run")
	defer span.Close(nil)
	if log.V(1) {
		clog.Infof(ctx, "run %s [allow-localfallback=%t]", step.cmd.Desc, allowLocalFallback)
	}
	if step.cmd.Pure && len(step.cmd.Platform) > 0 && step.cmd.Platform["container-image"] != "" && b.remoteExec != nil {
		err := b.runRemote(ctx, step)
		if err == nil {
			// need to check remote outptus matches cmd.Outputs?
			return nil
		}
		if errors.Is(err, context.Canceled) {
			return err
		}
		if errors.Is(err, reapi.ErrBadPlatformContainerImage) {
			return err
		}
		if !allowLocalFallback {
			return fmt.Errorf("no allow-localfallback: %w", err)
		}
		if errors.Is(err, errNotRelocatable) {
			clog.Errorf(ctx, "not relocatable: %v", err)
			return err
		}
		b.stats.localFallback(ctx)
		if experiments.Enabled("no-fallback", "remote-exec %s failed. no-fallback", step) {
			return fmt.Errorf("remote-exec %s failed. no-fallback: %w", step, err)
		}
		step.metrics.Fallback = true
	}
	if !allowLocalFallback {
		return errors.New("no allow-localfallback")
	}
	return b.runLocal(ctx, step)
}

func (b *Builder) outputs(ctx context.Context, step *Step) error {
	ctx, span := trace.NewSpan(ctx, "outputs")
	defer span.Close(nil)
	span.SetAttr("outputs", len(step.cmd.Outputs))
	localOutputs := step.def.LocalOutputs()
	span.SetAttr("output-local", len(localOutputs))
	seen := make(map[string]bool)
	for _, o := range localOutputs {
		if seen[o] {
			continue
		}
		seen[o] = true
	}

	clog.Infof(ctx, "outputs %d->%d", len(step.cmd.Outputs), len(localOutputs))
	allowMissing := step.def.Binding("allow_missing_outputs") != ""
	for _, out := range step.cmd.Outputs {
		// force to output local for inputs for gcc deps or msvc showIncludes
		// .json for tsconfig.json, .js for grit etc.
		// need to check against step.cmd.Outputs, not step.def.Outputs, since
		// handler may add to step.cmd.Outputs.
		// make it configurable via starlark?
		switch filepath.Ext(out) {
		case ".h", ".hxx", ".hpp", ".inc", ".c", ".cc", "cxx", ".cpp", ".m", ".mm", ".json", ".js", ".ts":
			if seen[out] {
				continue
			}
			localOutputs = append(localOutputs, out)
			seen[out] = true
		}
		if b.outputLocal != nil && b.outputLocal(ctx, out) {
			if seen[out] {
				continue
			}
			localOutputs = append(localOutputs, out)
			seen[out] = true
		}
		_, err := b.hashFS.Stat(ctx, step.cmd.ExecRoot, out)
		if err != nil {
			if allowMissing {
				clog.Warningf(ctx, "missing outputs %s: %v", out, err)
				var outs []string
				for _, f := range localOutputs {
					if f == out {
						continue
					}
					outs = append(outs, f)
				}
				localOutputs = outs
				continue
			}
			return fmt.Errorf("missing outputs %s: %w", out, err)
		}
	}
	if len(localOutputs) > 0 {
		err := b.hashFS.Flush(ctx, step.cmd.ExecRoot, localOutputs)
		if err != nil {
			return fmt.Errorf("failed to flush outputs to local %s: %w", step.cmd, err)
		}
	}
	return nil
}

func (b *Builder) phonyDone(ctx context.Context, step *Step) error {
	b.plan.done(ctx, step, step.def.Outputs())
	return nil
}

func (b *Builder) done(ctx context.Context, step *Step) error {
	ctx, span := trace.NewSpan(ctx, "done")
	defer span.Close(nil)
	var outputs []string
	allowMissing := step.def.Binding("allow_missing_outputs") != ""
	for _, out := range step.cmd.Outputs {
		out := out
		var mtime time.Time
		if log.V(1) {
			clog.Infof(ctx, "output -> %s", out)
		}
		fi, err := b.hashFS.Stat(ctx, step.cmd.ExecRoot, out)
		if err != nil {
			if allowMissing {
				clog.Warningf(ctx, "missing output %s: %v", out, err)
				continue
			}
			if !b.dryRun {
				return fmt.Errorf("output %s for %s: %w", out, step, err)
			}
		}
		if fi != nil {
			mtime = fi.ModTime()
		}
		if log.V(1) {
			clog.Infof(ctx, "become ready: %s %s", out, mtime)
		}
		outputs = append(outputs, out)
	}
	b.stats.done(step.cmd.Pure)
	b.plan.done(ctx, step, outputs)
	return nil
}

func (b *Builder) cacheHit(ctx context.Context, step *Step) {
	b.progress.step(ctx, b, step, "c "+step.cmd.Desc)
}

func (b *Builder) skipped(ctx context.Context, step *Step) {
	b.progress.step(ctx, b, step, "- "+step.cmd.Desc)
}

func (b *Builder) started(ctx context.Context, step *Step) {
	step.SetPhase(stepStart)
	step.startTime = time.Now()
	b.progress.step(ctx, b, step, "S "+step.cmd.Desc)
}

func (b *Builder) finished(ctx context.Context, step *Step) {
	step.SetPhase(stepDone)
	b.progress.step(ctx, b, step, "F "+step.cmd.Desc)
}

func (b *Builder) prepareLocalInputs(ctx context.Context, step *Step) error {
	ctx, span := trace.NewSpan(ctx, "prepare-local-inputs")
	defer span.Close(nil)
	inputs := step.cmd.AllInputs()
	span.SetAttr("inputs", len(inputs))
	start := time.Now()
	if log.V(1) {
		clog.Infof(ctx, "prepare-local-inputs %d", len(inputs))
	}
	err := b.hashFS.Flush(ctx, step.cmd.ExecRoot, inputs)
	clog.Infof(ctx, "prepare-local-inputs %d %s: %v", len(inputs), time.Since(start), err)
	return err
}

func (b *Builder) prepareLocalOutdirs(ctx context.Context, step *Step) error {
	ctx, span := trace.NewSpan(ctx, "prepare-local-outdirs")
	defer span.Close(nil)

	seen := make(map[string]bool)
	for _, out := range step.cmd.Outputs {
		outdir := filepath.Dir(out)
		if seen[outdir] {
			continue
		}
		clog.Infof(ctx, "prepare outdirs %s", outdir)
		err := b.hashFS.Mkdir(ctx, b.path.ExecRoot, outdir)
		if err != nil {
			return fmt.Errorf("prepare outdirs %s: %w", outdir, err)
		}
		seen[outdir] = true
	}
	b.hashFS.Forget(ctx, b.path.ExecRoot, step.cmd.Outputs)
	return nil
}

var errNotRelocatable = errors.New("request is not relocatable")

func (b *Builder) updateDeps(ctx context.Context, step *Step) error {
	ctx, span := trace.NewSpan(ctx, "update-deps")
	defer span.Close(nil)
	if len(step.cmd.Outputs) == 0 {
		clog.Warningf(ctx, "update deps: no outputs")
		return nil
	}
	output, err := filepath.Rel(step.cmd.Dir, step.cmd.Outputs[0])
	if err != nil {
		clog.Warningf(ctx, "update deps: failed to get rel %s,%s: %v", step.cmd.Dir, step.cmd.Outputs[0], err)
		return nil
	}
	fi, err := b.hashFS.Stat(ctx, step.cmd.ExecRoot, step.cmd.Outputs[0])
	if err != nil {
		clog.Warningf(ctx, "update deps: missing outputs %s: %v", step.cmd.Outputs[0], err)
		return nil
	}
	deps, err := depsAfterRun(ctx, b, step)
	if err != nil {
		clog.Warningf(ctx, "update deps: %v", err)
		return err
	}
	if len(deps) == 0 {
		return nil
	}
	var updated bool
	if step.fastDeps {
		// if fastDeps case, we already know the correct deps for this cmd.
		// just update for local deps log for incremental build.
		updated, err = step.def.RecordDeps(ctx, output, fi.ModTime(), deps)
	} else {
		// otherwise, update both local and shared.
		updated, err = b.recordDepsLog(ctx, step.def, output, step.cmd.CmdHash, fi.ModTime(), deps)
	}
	if err != nil {
		clog.Warningf(ctx, "update deps: failed to record deps %s, %s, %s, %s: %v", output, hex.EncodeToString(step.cmd.CmdHash), fi.ModTime(), deps, err)
	}
	clog.Infof(ctx, "update deps=%s: %s %s %d updated:%t pure:%t/%t->true", step.cmd.Deps, output, hex.EncodeToString(step.cmd.CmdHash), len(deps), updated, step.cmd.Pure, step.cmd.Pure)
	span.SetAttr("deps", len(deps))
	span.SetAttr("updated", updated)
	for i := range deps {
		deps[i] = b.path.MustFromWD(deps[i])
	}
	depsFixCmd(ctx, b, step, deps)
	return nil
}

func (b *Builder) captureLocalOutputs(ctx context.Context, step *Step) error {
	ctx, span := trace.NewSpan(ctx, "capture-local-outputs")
	defer span.Close(nil)
	span.SetAttr("outputs", len(step.cmd.Outputs))
	result := step.cmd.ActionResult()
	if result.GetExitCode() != 0 {
		return nil
	}
	entries, err := step.cmd.HashFS.Entries(ctx, step.cmd.ExecRoot, step.cmd.Outputs)
	if err != nil {
		return fmt.Errorf("failed to get output fs entries %s: %w", step, err)
	}
	for _, entry := range entries {
		switch {
		case entry.IsDir():
			clog.Warningf(ctx, "unexpected output directory %s", entry.Name)
		case entry.IsSymlink():
			result.OutputFileSymlinks = append(result.OutputFileSymlinks, &rpb.OutputSymlink{
				Path:   entry.Name,
				Target: entry.Target,
			})
		default:
			result.OutputFiles = append(result.OutputFiles, &rpb.OutputFile{
				Path:         entry.Name,
				Digest:       entry.Data.Digest().Proto(),
				IsExecutable: entry.IsExecutable,
			})
		}
	}
	return nil
}

func (b *Builder) runLocal(ctx context.Context, step *Step) error {
	ctx, span := trace.NewSpan(ctx, "run-local")
	defer span.Close(nil)
	clog.Infof(ctx, "run local %s", step.cmd.Desc)
	step.cmd.RemoteWrapper = ""

	step.SetPhase(stepInput)
	// expand inputs, so prepare local inputs flush them?
	depsExpandInputs(ctx, b, step)
	err := b.prepareLocalInputs(ctx, step)
	if err != nil && !experiments.Enabled("ignore-missing-local-inputs", "step %s missing inputs: %v", step, err) {
		return err
	}
	err = b.prepareLocalOutdirs(ctx, step)
	if err != nil {
		return err
	}
	if localexec.TraceEnabled(ctx) {
		// check impure explicitly set in config,
		// rather than step.cmd.Pure.
		// step.cmd.Pure may be false when config is not set
		// for the step too, but we want to disable
		// file-access-trace only for the step with impure=true.
		// http://b/261655377 errorprone_plugin_tests: too slow under strace?
		impure := step.def.Binding("impure") == "true"
		x := experiments.Enabled("no-file-access-trace", "disabled file-access-trace")
		if !impure && !x {
			step.cmd.FileTrace = &execute.FileTrace{}
		} else {
			clog.Warningf(ctx, "disable file-access-trace impure=%t no-file-access-trace=%t", impure, x)
		}
	}
	queueTime := time.Now()
	var dur time.Duration
	err = b.localSema.Do(ctx, func(ctx context.Context) error {
		clog.Infof(ctx, "step state: local exec")
		step.SetPhase(stepLocalRun)
		started := time.Now()
		err := b.localExec.Run(ctx, step.cmd)
		dur = time.Since(started)
		step.SetPhase(stepOutput)
		b.stats.localDone(ctx, err)
		if step.cmd.ActionResult() != nil {
			if step.cmd.ActionResult().ExecutionMetadata == nil {
				step.cmd.ActionResult().ExecutionMetadata = &rpb.ExecutedActionMetadata{}
			}
			step.cmd.ActionResult().ExecutionMetadata.QueuedTimestamp = tspb.New(queueTime)
			step.cmd.ActionResult().ExecutionMetadata.WorkerStartTimestamp = tspb.New(started)
		}
		step.metrics.RunTime = IntervalMetric(time.Since(started))
		step.metrics.done(ctx, step)
		return err
	})
	if err != nil {
		return err
	}
	if !errors.Is(err, context.Canceled) {
		if step.cmd.FileTrace != nil {
			cerr := b.checkTrace(ctx, step, dur)
			if cerr != nil {
				clog.Warningf(ctx, "failed to check trace %v", cerr)
				if err == nil {
					err = cerr
				}
			}
		} else {
			b.logLocalExec(ctx, step, dur)
		}
	}
	if err != nil {
		return err
	}
	err = b.updateDeps(ctx, step)
	if err != nil {
		return err
	}
	err = b.captureLocalOutputs(ctx, step)
	if err != nil {
		return err
	}
	return nil
}

func (b *Builder) runRemote(ctx context.Context, step *Step) error {
	// TODO(b/266518906): migrate from infra_internal/experimental
	return errors.New("not implemented")
}

func (b *Builder) failedToRun(ctx context.Context, cmd *execute.Cmd, err error) {
	clog.Warningf(ctx, "Failed to exec: %v", err)
	if errors.Is(err, context.Canceled) || ctx.Err() != nil {
		return
	}
	var output string
	if len(cmd.Outputs) > 0 {
		output = cmd.Outputs[0]
		if strings.HasPrefix(output, cmd.Dir+"/") {
			output = "./" + strings.TrimPrefix(output, cmd.Dir+"/")
		}
	}
	var msgs []string
	msgs = append(msgs, "\n", fmt.Sprintf("\nFAILED: %s %s\n%q %q\n%q\n", cmd, cmd.Desc, cmd.ActionName, output, cmd.Command()))
	rsp := cmd.RSPFile
	if rsp != "" {
		msgs = append(msgs, fmt.Sprintf(" %s=%q\n", rsp, cmd.RSPFileContent))
	}
	ui.PrintLines(msgs...)
	os.Stdout.Write(cmd.Stdout())
	os.Stderr.Write(append(cmd.Stderr(), '\n'))
}

func logLocalExecArgs(cmdArgs []string) []string {
	var args []string
	if len(cmdArgs) > 10 {
		args = append(args, cmdArgs[:10]...)
		args = append(args, "...")
	} else {
		args = append(args, cmdArgs...)
	}
	return args
}

func (b *Builder) logLocalExec(ctx context.Context, step *Step, dur time.Duration) {
	args := logLocalExecArgs(step.cmd.Args)
	allOutputs := step.cmd.AllOutputs()
	var output string
	if len(allOutputs) > 0 {
		output = allOutputs[0]
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, `cmd: %s pure:%t/unknown restat:%t %s
action: %s %s
args: %q %d

`,
		step, step.cmd.Pure, step.cmd.Restat, dur,
		step.cmd.ActionName, output,
		args, dur.Milliseconds())
	_, err := b.localexecLogWriter.Write(buf.Bytes())
	if err != nil {
		clog.Warningf(ctx, "failed to log localexec: %v", err)
	}
}

func (b *Builder) checkTrace(ctx context.Context, step *Step, dur time.Duration) error {
	// TODO(b/266518906): migrate from infra_internal/experimental
	return nil
}
