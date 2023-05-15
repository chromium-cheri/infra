// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scandeps

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/o11y/trace"
	"infra/build/siso/reapi/merkletree"
	"infra/build/siso/sync/semaphore"

	log "github.com/golang/glog"
)

var cppScanSema = semaphore.New("cppscan", runtime.NumCPU())

type scanner struct {
	fs        *filesystem
	execRoot  string
	inputDeps map[string][]string
	sysroots  []string

	// search path: i.e. -I
	searchPaths []string
	// dir stack for #include "...".
	dirstack    []string
	maxDirstack int

	// input stack
	inputs []string

	// macros for "xxx" or <xxx>.
	// macro may have various values
	// e.g.
	// #ifdef NDEBUG
	// # define MACRO X
	// #else
	// # define MACRO Y
	// #endif
	//  MACRO -> [X, Y]
	macros map[string][]string

	// result
	visited map[string]bool

	visitedDirs map[string]bool

	// name -> dir -> visited
	included map[string]map[string]bool

	// filename -> has #include MACRO
	macroInclude map[string]bool

	// incname -> dirs
	// include of incname should be processed again for dirs
	// as incname contains #include MACRO and MACRO may have been changed.
	macroDirs map[string][]string

	// incname -> index of dirs
	// include of incname was processed by the index of dirs,
	// so no need to process it again.
	nameDirs map[string]int

	// true:exist false:notExist noEntry:not-checked-yet
	dirs  map[string]bool
	files map[string]*scanResult

	// top entries exist in searchPaths
	// dir -> entries
	topEnts map[string]map[string]bool

	// allocation
	ds      []string
	pathbuf bytes.Buffer
	names   []string
}

type scanResult struct {
	mu sync.Mutex

	done     bool
	includes []string
	defines  map[string][]string
	err      error
}

func (fsys *filesystem) scanner(ctx context.Context, execRoot string, inputDeps map[string][]string, sysroots []string) *scanner {
	s := &scanner{
		fs:           fsys,
		execRoot:     execRoot,
		inputDeps:    inputDeps,
		sysroots:     sysroots,
		macros:       make(map[string][]string),
		visited:      make(map[string]bool),
		visitedDirs:  make(map[string]bool),
		included:     make(map[string]map[string]bool),
		macroInclude: make(map[string]bool),
		macroDirs:    make(map[string][]string),
		nameDirs:     make(map[string]int),
		dirs:         make(map[string]bool),
		files:        make(map[string]*scanResult),
		topEnts:      make(map[string]map[string]bool),
	}
	for _, dir := range sysroots {
		s.addDir(ctx, dir, false)
	}
	return s
}

func (s *scanner) pushInputs(ins ...string) {
	s.inputs = append(s.inputs, "") // pop dir
	for i := len(ins) - 1; i >= 0; i-- {
		s.inputs = append(s.inputs, ins[i])
	}
}

func (s *scanner) pushMacroInputs(ins ...string) {
	s.inputs = append(s.inputs, "") // pop dir
	// only include macro again.
	for i := len(ins) - 1; i >= 0; i-- {
		if isMacro(ins[i]) {
			s.inputs = append(s.inputs, ins[i])
		}
	}
}

func (s *scanner) hasInputs() bool {
	return len(s.inputs) > 0
}

func (s *scanner) popInput() string {
	in := s.inputs[len(s.inputs)-1]
	s.inputs = s.inputs[:len(s.inputs)-1]
	return in
}

func (s *scanner) nextInputs(ctx context.Context) []string {
	for s.hasInputs() {
		incname := s.popInput()
		if incname == "" {
			s.popDir(ctx)
			continue
		}
		s.names = s.names[:0]
		s.names = cppExpandMacros(ctx, s.names, incname, s.macros)
		return s.names
	}
	return nil
}

func (s *scanner) addInputs(ctx context.Context, ins ...string) {
	s.inputs = append(append([]string(nil), ins...), s.inputs...)
}

func (s *scanner) setMacros(ctx context.Context, macros map[string]string) {
	for k, v := range macros {
		s.macros[k] = append(s.macros[k], v)
	}
}

func (s *scanner) updateMacros(ctx context.Context, macros map[string][]string) {
	for k, vs := range macros {
		seen := make(map[string]bool)
		for _, v := range s.macros[k] {
			seen[v] = true
		}
		for _, v := range vs {
			if seen[v] {
				continue
			}
			seen[v] = true
			s.macros[k] = append(s.macros[k], v)
		}
	}
}

func (s *scanner) addSource(ctx context.Context, fname string) {
	// add dir and include as if #include "basename".
	s.pushDir(ctx, filepath.ToSlash(filepath.Dir(fname)))
	base := filepath.Base(fname)
	s.pushInputs(`"` + base + `"`)
}

func (s *scanner) pushDir(ctx context.Context, dir string) {
	s.dirstack = append(s.dirstack, dir)
	if len(s.dirstack) > s.maxDirstack {
		s.maxDirstack = len(s.dirstack)
	}
	s.addDir(ctx, dir, false)
	if log.V(1) {
		clog.Infof(ctx, "push dir <- %s", dir)
	}
}

func (s *scanner) popDir(ctx context.Context) {
	dir := s.dirstack[len(s.dirstack)-1]
	s.dirstack = s.dirstack[:len(s.dirstack)-1]
	if log.V(1) {
		clog.Infof(ctx, "pop dir -> %s", dir)
	}
}

func (s *scanner) addDir(ctx context.Context, dir string, searchPath bool) {
	if s.visitedDirs[dir] {
		// dir may be added to dir stack, but not in searchPaths yet?
		if searchPath {
			for _, p := range s.searchPaths {
				if dir == p {
					return
				}
			}
			s.searchPaths = append(s.searchPaths, dir)
			if log.V(1) {
				clog.Infof(ctx, "add dir:%d %s", len(s.searchPaths), dir)
			}
		}
		return
	}
	s.visitedDirs[dir] = true
	dirheaders := dir + ":headers"
	if _, ok := s.inputDeps[dirheaders]; ok {
		// handled by TreeInputs.
		return
	}
	// create directory for search ../config.h or so.
	s.visited[dir] = true

	if files, ok := s.inputDeps[dir]; ok {
		for len(files) > 0 {
			f := files[0]
			files = files[1:]
			if s.visited[f] {
				continue
			}
			s.visited[f] = true
			deps, ok := s.inputDeps[f]
			if ok {
				files = append(files, deps...)
			}
		}
	}
	for _, sysinc := range s.sysroots {
		if dir == sysinc || strings.HasPrefix(dir, sysinc+"/") {
			return
		}
	}
	if log.V(1) {
		clog.Infof(ctx, "add dir readdir %s", dir)
	}
	dents, err := s.fs.ReadDir(ctx, s.execRoot, dir)
	if err != nil {
		clog.Warningf(ctx, "failed in readdir %s: %v", dir, err)
		return
	}
	s.topEnts[dir] = dents
	if searchPath {
		s.searchPaths = append(s.searchPaths, dir)
		if log.V(1) {
			clog.Infof(ctx, "add dir:%d readdir %s -> %d", len(s.searchPaths), dir, len(dents))
		}
	} else {
		if log.V(1) {
			clog.Infof(ctx, "add dir readdir %s -> %d", dir, len(dents))
		}
	}
}

func (s *scanner) checkDir(dname string) (bool, bool) {
	exist, ok := s.dirs[dname]
	if ok {
		return exist, ok
	}
	base := filepath.Base(dname)
	var m *sync.Map
	v, ok := s.fs.dirs.Load(base)
	if ok {
		m = v.(*sync.Map)
	} else {
		v, _ := s.fs.dirs.LoadOrStore(base, new(sync.Map))
		m = v.(*sync.Map)
	}
	v, ok = m.Load(filepath.ToSlash(filepath.Join(s.execRoot, dname)))
	if ok {
		exist = v.(bool)
		s.dirs[dname] = exist
		return exist, true
	}
	return false, false
}

func (s *scanner) setDir(dname string, exist bool) {
	s.dirs[dname] = exist
	v, _ := s.fs.dirs.LoadOrStore(filepath.Base(dname), new(sync.Map))
	m := v.(*sync.Map)
	m.Store(filepath.ToSlash(filepath.Join(s.execRoot, dname)), exist)
}

func (s *scanner) checkFile(fname string) (*scanResult, bool) {
	sr, ok := s.files[fname]
	if ok {
		return sr, ok
	}
	base := filepath.Base(fname)
	v, ok := s.fs.files.Load(base)
	if !ok {
		return nil, false
	}
	m := v.(*sync.Map)
	v, ok = m.Load(filepath.ToSlash(filepath.Join(s.execRoot, fname)))
	if ok {
		sr = v.(*scanResult)
		s.files[fname] = sr
		return sr, true
	}
	return nil, false
}

func (s *scanner) setFile(fname string, sr *scanResult) {
	s.files[fname] = sr
	v, _ := s.fs.files.LoadOrStore(filepath.Base(fname), new(sync.Map))
	m := v.(*sync.Map)
	m.Store(filepath.ToSlash(filepath.Join(s.execRoot, fname)), sr)
}

func (s *scanner) find(ctx context.Context, name string) (string, error) {
	if name == "" {
		return "", io.EOF
	}
	form := name[0] // '"' or '<'
	name = name[1 : len(name)-1]
	included, ok := s.included[name]
	if !ok {
		included = make(map[string]bool)
		s.included[name] = included
	}
	top := topElem(name)
	ds := s.ds[:0]
	if form == '"' {
		for i := len(s.dirstack) - 1; i >= 0; i-- {
			ds = append(ds, s.dirstack[i])
		}
	}
	qi := len(ds)
	ds = append(ds, s.macroDirs[name]...)
	mi := len(ds)
	// XXX: support include_next properly?
	ds = append(ds, s.searchPaths[s.nameDirs[name]:]...)
	if len(ds) == 0 {
		return "", nil
	}
	if log.V(1) {
		clog.Infof(ctx, "find %q dirs:%d", name, len(ds))
		clog.Infof(ctx, "dirs %d %d %q", qi, mi, ds)
	}
	for i, dir := range ds {
		if included[dir] {
			continue
		}
		included[dir] = true
		if log.V(1) {
			clog.Infof(ctx, "find check %s/%s", dir, name)
		}
		if top != ".." && (i < qi || i >= mi) {
			// check top exists in the dir.
			// no need to check for macroDirs (it was already checked).
			if !s.topEnts[dir][top] {
				if log.V(1) {
					clog.Infof(ctx, "not found in %s for top:%s", dir, top)
				}
				continue
			}
		}
		incpath := s.pathJoin(dir, name)
		if log.V(1) {
			clog.Infof(ctx, "find path %s/%s -> %s", dir, name, incpath)
		}
		if !filepath.IsLocal(incpath) {
			// out of execroot?
			if log.V(1) {
				clog.Infof(ctx, "find not local")
			}
			continue
		}
		if v, ok := s.visited[incpath]; ok {
			if !v {
				if log.V(1) {
					clog.Infof(ctx, "find visited not found")
				}
				continue
			}
			if !s.macroInclude[incpath] {
				if log.V(1) {
					clog.Infof(ctx, "find visited")
				}
				if i > mi {
					s.nameDirs[name] += i - mi
				}
				return "", nil
			}
		}
		incpath = s.fs.pathIntern(incpath)
		sr, err := s.scanResult(ctx, incpath)
		if err != nil {
			s.visited[incpath] = false
			if errors.Is(err, fs.ErrNotExist) {
				if log.V(1) {
					clog.Infof(ctx, "find %s: %v", incpath, err)
				}
				continue
			}
			clog.Warningf(ctx, "find %s: %v", incpath, err)
			continue
		}
		err = s.scanFile(ctx, incpath, sr)
		if err != nil {
			s.visited[incpath] = false
			clog.Warningf(ctx, "scanFile %s: %v", incpath, err)
			continue
		}

		s.visited[incpath] = true
		s.macroCheck(ctx, dir, name, incpath, sr.includes)

		// #include in incpath may include from
		// the dir of incpath.
		dir := path.Dir(incpath)
		s.pushDir(ctx, dir)

		if log.V(1) {
			clog.Infof(ctx, "find %s -> includes:%q defines:%q", incpath, sr.includes, sr.defines)
		}

		s.updateMacros(ctx, sr.defines)
		if i >= qi && i < mi {
			s.pushMacroInputs(sr.includes...)
		} else {
			s.pushInputs(sr.includes...)
		}
		if i > mi {
			s.nameDirs[name] += i - mi
		}
		return incpath, nil
	}
	s.nameDirs[name] = len(ds) - mi
	if log.V(1) {
		clog.Infof(ctx, "find %s %v", name, fs.ErrNotExist)
	}
	return "", fs.ErrNotExist
}

func topElem(name string) string {
	name = strings.TrimPrefix(name, "./")
	i := strings.IndexByte(name, '/')
	if i > 0 {
		return name[:i]
	}
	return name
}

func (s *scanner) scanResult(ctx context.Context, incpath string) (*scanResult, error) {
	fname := filepath.ToSlash(incpath)
	if sr, ok := s.checkFile(fname); ok {
		if sr == nil {
			return nil, fs.ErrNotExist
		}
		return sr, nil
	}
	i := -1
	for {
		j := strings.IndexByte(fname[i+1:], '/')
		if j < 0 {
			break
		}
		i += 1 + j
		dirname := fname[:i]
		exist, ok := s.checkDir(dirname)
		if ok {
			if exist {
				continue
			}
			return nil, fs.ErrNotExist
		}
		fi, err := s.fs.hashfs.Stat(ctx, s.execRoot, dirname)
		if err != nil {
			s.setDir(dirname, false)
			return nil, fs.ErrNotExist
		}
		if !fi.IsDir() {
			s.setDir(dirname, false)
			return nil, fs.ErrNotExist
		}
		s.setDir(dirname, true)
	}
	fi, err := s.fs.hashfs.Stat(ctx, s.execRoot, fname)
	if err != nil {
		s.setFile(fname, nil)
		return nil, fs.ErrNotExist
	}
	me := fi.Sys().(merkletree.Entry)
	if me.IsDir() {
		s.setDir(fname, true)
		s.setFile(fname, nil)
		return nil, fs.ErrInvalid
	}
	if me.IsSymlink() {
		s.setFile(fname, nil)
		return nil, fs.ErrInvalid
	}
	sr := &scanResult{}
	s.setFile(fname, sr)
	if strings.HasSuffix(fname, ".o") || strings.HasSuffix(fname, ".obj") {
		logFname := fname
		clog.Warningf(ctx, "scan %s obj file?", logFname)
		return sr, nil
	}
	return sr, nil
}

func (s *scanner) scanFile(ctx context.Context, fname string, sr *scanResult) error {
	sr.mu.Lock()
	defer sr.mu.Unlock()
	if sr.done {
		return sr.err
	}
	ctx, span := trace.NewSpan(ctx, "scanFile")
	defer span.Close(nil)
	fname = filepath.ToSlash(fname)

	buf, err := s.fs.hashfs.ReadFile(ctx, s.execRoot, fname)
	if err != nil {
		return sr.err
	}
	var includes []string
	var defines map[string][]string
	err = cppScanSema.Do(ctx, func(ctx context.Context) error {
		var err error
		includes, defines, err = cppScan(ctx, fname, buf)
		return err
	})
	sr.err = err
	sr.includes = make([]string, 0, len(includes))
	for _, incname := range includes {
		sr.includes = append(sr.includes, s.fs.intern(incname))
	}
	sr.defines = make(map[string][]string, len(defines))
	for k, v := range defines {
		k := s.fs.intern(k)
		values := make([]string, 0, len(v))
		for _, val := range v {
			values = append(values, s.fs.intern(val))
		}
		sr.defines[k] = values
	}
	sr.done = true
	return sr.err
}

func (s *scanner) macroCheck(ctx context.Context, dir, name, incpath string, incnames []string) {
	for _, iname := range incnames {
		if isMacro(iname) {
			// incname uses macro.
			// need to try include again
			// because macro value may have been changed.
			if !s.macroInclude[incpath] {
				s.macroDirs[name] = append(s.macroDirs[name], dir)
			}
			s.macroInclude[incpath] = true
			s.included[name][dir] = false
			return
		}
	}
}

func (s *scanner) pathJoin(dir, fname string) string {
	s.pathbuf.Reset()
	if dir == "" || dir == "." {
		return fname
	}
	if strings.HasPrefix(fname, ".") {
		// e.g. "./foo.h", "../foo/bar.h"
		return path.Join(dir, fname)
	}
	// no path.Clean
	s.pathbuf.WriteString(dir)
	s.pathbuf.WriteByte('/')
	s.pathbuf.WriteString(fname)
	return s.pathbuf.String()
}

func (s *scanner) results() []string {
	results := make([]string, 0, len(s.visited))
	for k, v := range s.visited {
		if k == "" {
			continue
		}
		if strings.Contains(k, ":") {
			continue
		}
		if !v {
			continue
		}
		results = append(results, k)
	}
	sort.Strings(results)
	return results
}
