// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package ninjaquery is ninja_query subcommand to query ninja build graph.
package ninjaquery

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/maruel/subcommands"
	"golang.org/x/sync/errgroup"

	"go.chromium.org/luci/common/cli"

	"infra/build/siso/hashfs"
	pb "infra/build/siso/hashfs/proto"
	"infra/build/siso/o11y/clog"
	"infra/build/siso/toolsupport/ninjautil"
	"infra/build/siso/toolsupport/shutil"
)

const usage = `query ninja build graph

 $ siso ninja_query -C <dir>

`

func Cmd() *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "ninja_query [-C <dir>] ...",
		ShortDesc: "query ninja build graph",
		LongDesc:  usage,
		CommandRun: func() subcommands.CommandRun {
			c := &run{}
			c.init()
			return c
		},
	}
}

type run struct {
	subcommands.CommandRunBase

	dir         string
	fname       string
	dbname      string
	fsopt       *hashfs.Option
	depsLogFile string
}

func (c *run) init() {
	c.Flags.StringVar(&c.dir, "C", ".", "ninja running directory to find build.ninja")
	c.Flags.StringVar(&c.fname, "f", "build.ninja", "input build filename (relative to -C)")
	c.Flags.StringVar(&c.dbname, "dbname", ".siso_build.db", "build graph db")
	c.fsopt = new(hashfs.Option)
	c.fsopt.StateFile = ".siso_fs_state"
	c.fsopt.RegisterFlags(&c.Flags)
	c.Flags.StringVar(&c.depsLogFile, "deps_log", ".siso_deps", "deps log filename (relative to -C)")
}

func (c *run) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.run(ctx, args)
	if err != nil {
		switch {
		case errors.Is(err, flag.ErrHelp):
			fmt.Fprintf(os.Stderr, "%v\n%s\n", err, usage)
		default:
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		return 1
	}
	return 0
}

func (c *run) run(ctx context.Context, args []string) (finalErr error) {
	analysis := IDEAnalysis{
		BuildArtifactRoot: c.dir,
	}
	defer func() {
		if finalErr != nil {
			analysis.Status.Code = Failure
			analysis.Status.Message = finalErr.Error()
			finalErr = nil
		} else {
			analysis.Status.Code = Ok
		}
		buf, err := json.MarshalIndent(analysis, "", " ")
		if err != nil {
			finalErr = err
			return
		}
		fmt.Printf("%s\n", buf)
		return
	}()

	// XXX: use ninja's initWorkdirs?

	// don't use $PWD for current directory
	// to avoid symlink issue. b/286779149
	pwd := os.Getenv("PWD")
	_ = os.Unsetenv("PWD") // no error for safe env key name.

	execRoot, err := os.Getwd()
	if pwd != "" {
		_ = os.Setenv("PWD", pwd) // no error to reset env with valid value.
	}
	if err != nil {
		return err
	}

	err = os.Chdir(c.dir)
	if err != nil {
		return err
	}
	var depsLog *ninjautil.DepsLog
	var fsm map[string]*pb.Entry
	var statedb *ninjautil.StateDB
	defer func() {
		if depsLog == nil {
			return
		}
		err := depsLog.Close()
		if err != nil {
			clog.Warningf(ctx, "close depslog: %v", err)
		}
	}()
	eg, gctx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		started := time.Now()
		var err error
		depsLog, err = ninjautil.NewDepsLog(gctx, c.depsLogFile)
		clog.Infof(ctx, "depslog in %s: %v", time.Since(started), err)
		return err
	})
	eg.Go(func() (finalErr error) {
		started := time.Now()
		defer func() {
			clog.Infof(ctx, "hashfs in %s: %v", time.Since(started), finalErr)
		}()
		fsstate, err := hashfs.Load(gctx, c.fsopt.StateFile)
		if err != nil {
			return err
		}
		fsm = hashfs.StateMap(fsstate)
		return nil
	})

	eg.Go(func() error {
		started := time.Now()
		state := ninjautil.NewState(c.dbname, nil)
		var err error
		statedb, err = state.StateDB(ctx)
		clog.Infof(ctx, "ninja build db in %s: %v", time.Since(started), err)
		return err
	})
	err = eg.Wait()
	if err != nil {
		return err
	}

	for _, arg := range args {
		var source sourceFile
		nid, err := statedb.LookupNode(ctx, arg)
		if err != nil {
			source.Status.Code = Failure
			source.Status.Message = fmt.Sprintf("lookup %q: %v", arg, err)
			analysis.Sources = append(analysis.Sources, source)
			continue
		}
		node, err := statedb.Node(ctx, nid)
		if err != nil {
			source.Status.Code = Failure
			source.Status.Message = fmt.Sprintf("lookup %q -> %d: %v", arg, nid, err)
			analysis.Sources = append(analysis.Sources, source)
			continue
		}
		source.Path = node.Path()
		source.WorkingDir = c.dir
		outs := node.OutEdges()
		if len(outs) == 0 {
			analysis.Sources = append(analysis.Sources, source)
			continue
		}
		eid := outs[0]
		outEdge, err := statedb.Edge(ctx, eid)
		if err != nil {
			source.Status.Code = Failure
			source.Status.Message = fmt.Sprintf("lookup edge of %q: %v", arg, err)
			analysis.Sources = append(analysis.Sources, source)
			continue
		}
		var out string
		if len(outEdge.Outputs()) > 0 {
			node, err := statedb.Node(ctx, outEdge.Outputs()[0])
			if err != nil {
				source.Status.Code = Failure
				source.Status.Message = fmt.Sprintf("lookup edge out of %q: %v", arg, err)
				analysis.Sources = append(analysis.Sources, source)
				continue
			}
			out = node.Path()
		}
		seen := make(map[string]bool)
		addInputs := func(fname string, needGenerated bool) {
			if seen[fname] {
				return
			}
			seen[fname] = true
			source.Deps = append(source.Deps, fname)
			if !needGenerated {
				return
			}
			generated := generatedFile{
				Path: fname,
			}
			fullpath := filepath.Join(execRoot, c.dir, fname)
			ent, ok := fsm[fullpath]
			if !ok {
				clog.Infof(ctx, "%s %s: not in hashfs entry %s", arg, fname, fullpath)
				// generated file, but not yet generated?
				source.Generated = append(source.Generated, generated)
				return
			}
			if len(ent.CmdHash) == 0 {
				// source file
				clog.Infof(ctx, "%s %s: not generated", arg, fname)
				return
			}
			// XXX: fetch content from RBE-CAS by digest?
			buf, err := os.ReadFile(fullpath)
			if err != nil {
				clog.Warningf(ctx, "%s %s: failed to get contents: %v", arg, fname, err)
				// XXX: report error?
				source.Generated = append(source.Generated, generated)
				return
			}
			generated.Contents = string(buf)
			source.Generated = append(source.Generated, generated)
		}
		needGenerated := true
		if out != "" {
			deps, _, err := depsLog.Get(ctx, out)
			if err != nil {
				clog.Warningf(ctx, "deps %s: %v", out, err)
			} else {
				for _, in := range deps {
					addInputs(in, needGenerated)
				}
				needGenerated = false
				// XXX: if deps is available, check generated from deps only?
			}
		}
		for _, in := range outEdge.Inputs() {
			node, err := statedb.Node(ctx, in)
			if err != nil {
				source.Status.Code = Failure
				source.Status.Message += fmt.Sprintf("lookup input #%d: %v ", in, err)
				continue
			}
			addInputs(node.Path(), needGenerated)
		}

		command := outEdge.Binding("command")
		cmdArgs, err := shutil.Split(command)
		if err != nil {
			cmdArgs = []string{"/bin/sh", "-c", command}
		}
		source.CompilerArguments = cmdArgs

		source.Status.Code = Ok
		analysis.Sources = append(analysis.Sources, source)

	}
	return nil

}
