// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package scandeps provides forged C/C++ dependency scanner.
// Compared with Goma's input processor, it uses deception to
// simplify C preprocessing.
//
// It only checks the following forms of #include
//
//	#include "foo.h"
//	#include <foo.h>
//	#include FOO_H
//
// to support last case, it also checks the following forms of #define
//
//	#define FOO_H "foo.h"
//	#define FOO_H <foo.h>
//	#define FOO_H OTHER_FOO_H
//
// It doesn't allow comments nor multiline (\ at the end of line)
// for the directives.
//
// Also it uses input_deps's label for sysroots etc.
// if include dir or sysroot dir has label with `:headers`,
// it adds files of the input_deps instead of scanning files
// in the dir.
package scandeps

import (
	"context"
	"errors"
	"fmt"
	"hash/maphash"
	"time"

	log "github.com/golang/glog"

	"infra/build/siso/hashfs"
	"infra/build/siso/o11y/clog"
	"infra/build/siso/o11y/trace"
)

// ScanDeps is C/C++ dependency scanner.
type ScanDeps struct {
	fs *filesystem

	inputDeps map[string][]string
}

// New creates new ScanDeps.
func New(hashfs *hashfs.HashFS, inputDeps map[string][]string) *ScanDeps {
	s := &ScanDeps{
		fs: &filesystem{
			hashfs: hashfs,
			seed:   maphash.MakeSeed(),
		},
		inputDeps: inputDeps,
	}
	hashfs.Notify(s.fs.update)
	return s
}

// Request is a request to scan deps.
type Request struct {
	// Defines are defined macros (on command line).
	// macro value would be `"path.h"` or `<path.h>`
	Defines map[string]string

	// Sources are source files.
	Sources []string

	// Dirs are include directory (search paths).
	Dirs []string

	// Frameworks []string

	// Sysroots are sysroot directory.
	// It also includes toolchain root directory.
	Sysroots []string
}

// Scan scans for req.
func (s *ScanDeps) Scan(ctx context.Context, execRoot string, req Request) ([]string, error) {
	ctx, span := trace.NewSpan(ctx, "scandeps")
	defer span.Close(nil)

	started := time.Now()

	scanner := s.fs.scanner(ctx, execRoot, s.inputDeps, req.Sysroots)
	scanner.setMacros(ctx, req.Defines)

	for _, s := range req.Sources {
		scanner.addSource(ctx, s)
	}
	for _, dir := range req.Dirs {
		scanner.addDir(ctx, dir, true)
	}

	setupDur := time.Since(started)
	if setupDur > 500*time.Millisecond {
		clog.Infof(ctx, "scan setup dirs:%d %s", len(req.Dirs), setupDur)
	}
	started = time.Now()

	icnt := 0
	ncnt := 0
	for scanner.hasInputs() {
		icnt++
		dur := time.Since(started)
		// deps-gcc avg 1.688s ?
		if dur > 1500*time.Millisecond {
			return nil, fmt.Errorf("too slow scandeps: dirs:%d ds:%d i:%d n:%d %s %s", len(req.Dirs), scanner.maxDirstack, icnt, ncnt, setupDur, dur)
		}
		names := scanner.nextInputs(ctx)
		if log.V(1) {
			// clog.Infof(ctx, "try include %s -> %q", incname, names)
		}
		for _, name := range names {
			ncnt++
			incpath, err := scanner.find(ctx, name)
			if err != nil {
				if errors.Is(err, ctx.Err()) {
					return nil, fmt.Errorf("timeout dirs:%d ds:%d i:%d n:%d %s %s: %w", len(req.Dirs), scanner.maxDirstack, icnt, ncnt, setupDur, time.Since(started), err)
				}
				// not found?
				continue
			}
			if incpath == "" {
				// already read?
				continue
			}
			if log.V(1) {
				clog.Infof(ctx, "include %s -> %s", name, incpath)
			}
			if deps, ok := s.inputDeps[incpath]; ok {
				if log.V(1) {
					// clog.Infof(ctx, "add inputDeps %q", deps)
				}
				scanner.addInputs(ctx, deps...)
			}
			// TODO: check name in visited (i.e. sysroots etc)?
			// if not found, the include file may be in sysroot or so?
		}
	}
	if ctx.Err() != nil {
		return nil, fmt.Errorf("scan dirs:%d ds:%d i:%d n:%d %s %s: %w", len(req.Dirs), scanner.maxDirstack, icnt, ncnt, setupDur, time.Since(started), ctx.Err())
	}
	results := scanner.results()
	return results, nil
}
