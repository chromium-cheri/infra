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
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	log "github.com/golang/glog"

	"infra/build/siso/hashfs"
	"infra/build/siso/o11y/clog"
	"infra/build/siso/o11y/trace"
	"infra/build/siso/reapi/digest"
	"infra/build/siso/reapi/merkletree"
)

// ScanDeps is C/C++ dependency scanner.
type ScanDeps struct {
	hashfs *hashfs.HashFS

	inputDeps map[string][]string

	m sync.Map // digest -> *scanResult

	symtab sync.Map // for incname, macros
}

// New creates new ScanDeps.
func New(hashfs *hashfs.HashFS, inputDeps map[string][]string) *ScanDeps {
	return &ScanDeps{
		hashfs:    hashfs,
		inputDeps: inputDeps,
	}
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

type fsstate struct {
	// true:exist false:notExist noEntry:not-checked-yet
	dirs map[string]bool
}

// Scan scans for req.
func (s *ScanDeps) Scan(ctx context.Context, execRoot string, req Request) ([]string, error) {
	ctx, span := trace.NewSpan(ctx, "scandeps")
	defer span.Close(nil)

	fss := fsstate{
		dirs: make(map[string]bool),
	}

	// macros for "xxx" or <xxx>.
	// macro may have various values
	// e.g.
	// #ifdef NDEBUG
	// # define MACRO X
	// #else
	// # define MACRO Y
	// #endif
	//  MACRO -> [X, Y]
	macros := make(map[string][]string)
	for k, v := range req.Defines {
		macros[k] = append(macros[k], v)
	}
	var inputs []string
	pushInputs := func(ins ...string) {
		for i := len(ins) - 1; i >= 0; i-- {
			inputs = append(inputs, ins[i])
		}
	}
	popInput := func() string {
		in := inputs[len(inputs)-1]
		inputs = inputs[:len(inputs)-1]
		return in
	}

	// filename -> true:visited
	visited := make(map[string]bool)

	macroInclude := make(map[string]bool) // filename -> has #include MACRO
	visitedDir := make(map[string]bool)   // for dir
	var dirs []string

	addDir := func(dir string) bool {
		if visitedDir[dir] {
			return true
		}
		visitedDir[dir] = true
		dirheaders := dir + ":headers"
		if files, ok := s.inputDeps[dirheaders]; ok {
			if log.V(1) {
				clog.Infof(ctx, "expand %s -> %d", dirheaders, len(files))
			}
			for len(files) > 0 {
				f := files[0]
				files = files[1:]
				if visited[f] {
					continue
				}
				visited[f] = true
				deps, ok := s.inputDeps[f]
				if ok {
					if log.V(1) {
						clog.Infof(ctx, "expand %s -> %d", f, len(deps))
					}
					files = append(files, deps...)
				}
			}
			return true
		}
		return false
	}
	for _, s := range req.Sources {
		// add dir and include as if #include "basename".
		base := path.Base(s)
		pushInputs(strconv.Quote(base))
		dir := path.Dir(s)
		if addDir(dir) {
			continue
		}
		dirs = append(dirs, dir)
	}
	for _, dir := range req.Dirs {
		if addDir(dir) {
			continue
		}
		dirs = append(dirs, dir)
	}
	for _, sysinc := range req.Sysroots {
		addDir(sysinc)
	}
	// incname -> dirs
	// include of incname should be processed again for dirs
	// as incname contains #include MACRO and MACRO may have been changed.
	nameMacro := make(map[string][]string)

	// incname -> index of dirs
	// include of incname was processed by the index of dirs,
	// so no need to process it again.
	nameDirs := make(map[string]int)
	for len(inputs) > 0 {
		incname := popInput()
		names := cppExpandMacros(ctx, incname, macros)
		if log.V(1) {
			clog.Infof(ctx, "try include %s -> %q", incname, names)
		}
		for _, name := range names {
			var ds []string
			ds = append(ds, nameMacro[name]...)
			ds = append(ds, dirs[nameDirs[name]:]...)
			if len(ds) == 0 {
				continue
			}
			found := false
			ndir := len(dirs)
			for _, dir := range ds {
				incpath := path.Join(dir, name)
				if _, ok := visited[incpath]; ok {
					if !macroInclude[incpath] {
						continue
					}
					if log.V(1) {
						clog.Infof(ctx, "recheck %s", incpath)
					}
				}
				if log.V(1) {
					clog.Infof(ctx, "check include %s", incpath)
				}
				if deps, ok := s.inputDeps[incpath]; ok {
					if log.V(1) {
						clog.Infof(ctx, "add inputDeps %q", deps)
					}
					inputs = append(append([]string(nil), deps...), inputs...)
				}
				// incpath = s.intern(incpath)
				d := s.stat(ctx, fss, execRoot, incpath)
				if d.IsZero() {
					continue
				}
				visited[incpath] = true
				found = true
				// #include in incpath may include from
				// the dir of incpath.
				dir := path.Dir(incpath)
				if !addDir(dir) {
					dirs = append(dirs, dir)
				}

				incnames, defines, err := s.scan(ctx, execRoot, incpath, d)
				if err != nil {
					return nil, err
				}
				if log.V(1) {
					clog.Infof(ctx, "scan %s -> %q macros:%v", incpath, incnames, defines)
				}
				for k, v := range defines {
					macros[k] = append(macros[k], v...)
				}
				pushInputs(incnames...)
			macroCheck:
				for _, iname := range incnames {
					switch iname[0] {
					case '<', '"':
					default:
						// incname uses macro.
						// need to try include again
						// because macro value
						// may have been changed.
						if !macroInclude[incpath] {
							nameMacro[name] = append(nameMacro[name], dir)
						}
						macroInclude[incpath] = true
						break macroCheck
					}
				}
			}
			nameDirs[name] = ndir
			// TODO: check name in visited (i.e. sysroots etc)?
			if !found {
				// the include file may be in sysroot or so?
				if log.V(1) {
					clog.Warningf(ctx, "scan %s not found in %q", name, dirs)
				}
			}
		}
	}
	results := make([]string, 0, len(visited))
	for k, v := range visited {
		if strings.Contains(k, ":") {
			continue
		}
		if !v {
			continue
		}
		results = append(results, k)
	}
	sort.Strings(results)
	return results, nil
}

func (s *ScanDeps) stat(ctx context.Context, fss fsstate, execRoot, fname string) digest.Digest {
	fname = filepath.ToSlash(fname)
	i := -1
	for {
		j := strings.IndexByte(fname[i+1:], '/')
		if j < 0 {
			break
		}
		i += 1 + j
		dirname := fname[:i]
		exist, ok := fss.dirs[dirname]
		if ok {
			if exist {
				continue
			}
			return digest.Digest{}
		}
		fi, err := s.hashfs.Stat(ctx, execRoot, dirname)
		if err != nil {
			if log.V(1) {
				clog.Infof(ctx, "stat failed %s for %s: %v", dirname, fname, err)
			}
			fss.dirs[dirname] = false
			return digest.Digest{}
		}
		if !fi.IsDir() {
			if log.V(1) {
				clog.Infof(ctx, "dir %s for %s: not dir", dirname, fname)
			}
			fss.dirs[dirname] = false
			return digest.Digest{}
		}
		fss.dirs[dirname] = true
	}
	fi, err := s.hashfs.Stat(ctx, execRoot, fname)
	if err != nil {
		if log.V(1) {
			clog.Infof(ctx, "stat failed %s: %v", fname, err)
		}
		return digest.Digest{}
	}
	me := fi.Sys().(merkletree.Entry)
	if me.IsDir() {
		fss.dirs[fname] = true
		return digest.Digest{}
	}
	if me.IsSymlink() {
		return digest.Digest{}
	}
	d := me.Data.Digest()
	return d
}

func (s *ScanDeps) scan(ctx context.Context, execRoot, fname string, d digest.Digest) ([]string, map[string][]string, error) {
	if strings.HasSuffix(fname, ".o") || strings.HasSuffix(fname, ".obj") {
		clog.Warningf(ctx, "scan %s obj file?", fname)
		return nil, nil, nil
	}
	if d.IsZero() {
		return nil, nil, nil
	}
	switch filepath.Ext(fname) {
	case ".c", ".cc", ".cxx", ".cpp", ".m", ".mm":
		sr := &scanResult{}
		return s.scanFile(ctx, execRoot, fname, sr)
	}
	v, loaded := s.m.LoadOrStore(d, &scanResult{})
	if !loaded {
		if log.V(1) {
			clog.Infof(ctx, "new scanResult for %s (%s)", d, fname)
		}
	}
	sr := v.(*scanResult)
	return s.scanFile(ctx, execRoot, fname, sr)
}

func (s *ScanDeps) scanFile(ctx context.Context, execRoot, fname string, sr *scanResult) ([]string, map[string][]string, error) {
	sr.mu.Lock()
	defer sr.mu.Unlock()
	if sr.done {
		return append([]string{}, sr.includes...), sr.defines, sr.err
	}
	buf, err := s.hashfs.ReadFile(ctx, execRoot, fname)
	if err != nil {
		sr.err = err
		return nil, nil, sr.err
	}
	includes, defines, err := cppScan(ctx, fname, buf)
	sr.err = err
	sr.includes = make([]string, 0, len(includes))
	for _, incname := range includes {
		sr.includes = append(sr.includes, s.intern(incname))
	}
	sr.defines = make(map[string][]string, len(defines))
	for k, v := range defines {
		k := s.intern(k)
		values := make([]string, 0, len(v))
		for _, val := range v {
			values = append(values, s.intern(val))
		}
		sr.defines[k] = values
	}
	sr.done = true
	return append([]string{}, sr.includes...), sr.defines, sr.err
}

func (s *ScanDeps) intern(v string) string {
	v = strings.Clone(v)
	vv, _ := s.symtab.LoadOrStore(v, v)
	return vv.(string)
}

type scanResult struct {
	mu sync.Mutex

	done     bool
	includes []string
	defines  map[string][]string
	err      error
}
