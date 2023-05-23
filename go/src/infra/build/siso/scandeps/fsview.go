// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scandeps

import (
	"bytes"
	"context"
	"io/fs"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	log "github.com/golang/glog"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/o11y/trace"
	"infra/build/siso/sync/semaphore"
)

var cppScanSema = semaphore.New("cppscan", runtime.NumCPU())

// fsview is a view of filesystem per scandeps process.
// It will reduce unnecessary contention to filesystem.
type fsview struct {
	fs        *filesystem
	execRoot  string
	inputDeps map[string][]string

	sysroots []string

	// search path: i.e. -I
	searchPaths []string

	visitedDirs map[string]bool

	// true:exist false:notExist noEntry:not-checked-yet
	dirs  map[string]bool
	files map[string]*scanResult

	// top entries exist in searchPaths
	// dir -> entries
	topEnts map[string]map[string]bool

	// result
	visited map[string]bool

	// allocations
	pathbuf bytes.Buffer
}

func (fv *fsview) addDir(ctx context.Context, dir string, searchPath bool) {
	if fv.visitedDirs[dir] {
		// dir may be added to dir stack, but not in searchPaths yet?
		if searchPath {
			for _, p := range fv.searchPaths {
				if dir == p {
					return
				}
			}
			fv.searchPaths = append(fv.searchPaths, dir)
			if log.V(1) {
				clog.Infof(ctx, "add dir:%d %s", len(fv.searchPaths), dir)
			}
		}
		return
	}
	fv.visitedDirs[dir] = true
	dirheaders := dir + ":headers"
	if _, ok := fv.inputDeps[dirheaders]; ok {
		// handled by TreeInputs.
		return
	}
	// create directory for search ../config.h or so.
	fv.visited[dir] = true

	if files, ok := fv.inputDeps[dir]; ok {
		for len(files) > 0 {
			f := files[0]
			files = files[1:]
			if fv.visited[f] {
				continue
			}
			fv.visited[f] = true
			deps, ok := fv.inputDeps[f]
			if ok {
				files = append(files, deps...)
			}
		}
	}
	for _, sysinc := range fv.sysroots {
		if dir == sysinc || strings.HasPrefix(dir, sysinc+"/") {
			return
		}
	}
	if log.V(1) {
		clog.Infof(ctx, "add dir readdir %s", dir)
	}
	dents, err := fv.fs.ReadDir(ctx, fv.execRoot, dir)
	if err != nil {
		clog.Warningf(ctx, "failed in readdir %s: %v", dir, err)
		return
	}
	fv.topEnts[dir] = dents
	if searchPath {
		fv.searchPaths = append(fv.searchPaths, dir)
		if log.V(2) {
			clog.Infof(ctx, "add dir:%d readdir %q -> %v", len(fv.searchPaths), dir, dents)
		}
	} else {
		if log.V(2) {
			clog.Infof(ctx, "add dir readdir %q -> %v", dir, dents)
		}
	}
}

func (fv *fsview) get(ctx context.Context, dir, name string) (string, *scanResult, error) {
	top := topElem(name)
	if top != ".." {
		if !fv.topEnts[dir][top] {
			if log.V(1) {
				clog.Infof(ctx, "not found in %s for top:%s", dir, top)
			}
			return "", nil, fs.ErrNotExist
		}
	}
	incpath := fv.pathJoin(dir, name)
	if log.V(1) {
		clog.Infof(ctx, "find path %s/%s -> %s", dir, name, incpath)
	}
	if !filepath.IsLocal(incpath) {
		// out of exxecroot?
		if log.V(1) {
			clog.Infof(ctx, "find not local")
		}
		return "", nil, fs.ErrNotExist
	}
	if v, ok := fv.visited[incpath]; ok {
		if !v {
			if log.V(1) {
				clog.Infof(ctx, "find visited not found")
			}
			return "", nil, fs.ErrNotExist
		}
	}
	incpath = fv.fs.pathIntern(incpath)
	sr, err := fv.scanFile(ctx, incpath)
	if err != nil {
		fv.visited[incpath] = false
		return "", nil, err
	}
	fv.visited[incpath] = true
	return incpath, sr, err
}

func (fv *fsview) scanFile(ctx context.Context, fname string) (*scanResult, error) {
	sr, err := fv.scanResult(ctx, fname)
	if err != nil {
		return sr, err
	}
	sr.mu.Lock()
	defer sr.mu.Unlock()
	if sr.done {
		return sr, sr.err
	}
	ctx, span := trace.NewSpan(ctx, "scanFile")
	defer span.Close(nil)

	buf, err := fv.fs.hashfs.ReadFile(ctx, fv.execRoot, fname)
	if err != nil {
		return sr, sr.err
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
		// TODO(b/282888305) intern incname to share string content.
		sr.includes = append(sr.includes, incname)
	}
	sr.defines = make(map[string][]string, len(defines))
	for k, v := range defines {
		// TODO(b/282888305) intern k to share string content.
		values := make([]string, 0, len(v))
		for _, val := range v {
			// TODO(b/282888305) intern val to share string content.
			values = append(values, val)
		}
		sr.defines[k] = values
	}
	sr.done = true
	return sr, sr.err
}

func (fv *fsview) scanResult(ctx context.Context, incpath string) (*scanResult, error) {
	fname := filepath.ToSlash(incpath)
	if sr, ok := fv.getFile(fname); ok {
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
		exist, ok := fv.checkDir(dirname)
		if ok {
			if exist {
				continue
			}
			return nil, fs.ErrNotExist
		}
		fi, err := fv.fs.hashfs.Stat(ctx, fv.execRoot, dirname)
		if err != nil {
			fv.setDir(dirname, false)
			return nil, fs.ErrNotExist
		}
		if !fi.IsDir() {
			fv.setDir(dirname, false)
			return nil, fs.ErrNotExist
		}
		fv.setDir(dirname, true)
	}
	fi, err := fv.fs.hashfs.Stat(ctx, fv.execRoot, fname)
	if err != nil {
		fv.setFile(fname, nil)
		return nil, fs.ErrNotExist
	}
	if fi.Mode().IsDir() {
		fv.setDir(fname, true)
		fv.setFile(fname, nil)
		return nil, fs.ErrInvalid
	}
	if !fi.Mode().IsRegular() {
		fv.setFile(fname, nil)
		return nil, fs.ErrInvalid
	}
	sr := &scanResult{}
	fv.setFile(fname, sr)
	if strings.HasSuffix(fname, ".o") || strings.HasSuffix(fname, ".obj") {
		logFname := fname
		clog.Warningf(ctx, "scan %s obj file?", logFname)
		return sr, nil
	}
	return sr, nil
}

func (fv *fsview) checkDir(dname string) (bool, bool) {
	exist, ok := fv.dirs[dname]
	if ok {
		return exist, ok
	}
	base := filepath.Base(dname)
	var m *sync.Map
	v, ok := fv.fs.dirs.Load(base)
	if ok {
		m = v.(*sync.Map)
	} else {
		v, _ := fv.fs.dirs.LoadOrStore(base, new(sync.Map))
		m = v.(*sync.Map)
	}
	v, ok = m.Load(filepath.ToSlash(filepath.Join(fv.execRoot, dname)))
	if ok {
		exist = v.(bool)
		fv.dirs[dname] = exist
		return exist, true
	}
	return false, false
}

func (fv *fsview) setDir(dname string, exist bool) {
	fv.dirs[dname] = exist
	v, _ := fv.fs.dirs.LoadOrStore(filepath.Base(dname), new(sync.Map))
	m := v.(*sync.Map)
	m.Store(filepath.ToSlash(filepath.Join(fv.execRoot, dname)), exist)
}

func (fv *fsview) getFile(fname string) (*scanResult, bool) {
	sr, ok := fv.files[fname]
	if ok {
		return sr, ok
	}
	base := filepath.Base(fname)
	v, ok := fv.fs.files.Load(base)
	if !ok {
		return nil, false
	}
	m := v.(*sync.Map)
	v, ok = m.Load(filepath.ToSlash(filepath.Join(fv.execRoot, fname)))
	if ok {
		sr = v.(*scanResult)
		fv.files[fname] = sr
		return sr, true
	}
	return nil, false
}

func (fv *fsview) setFile(fname string, sr *scanResult) {
	fv.files[fname] = sr
	v, _ := fv.fs.files.LoadOrStore(filepath.Base(fname), new(sync.Map))
	m := v.(*sync.Map)
	m.Store(filepath.ToSlash(filepath.Join(fv.execRoot, fname)), sr)
}

func (fv *fsview) results() []string {
	results := make([]string, 0, len(fv.visited))
	for k, v := range fv.visited {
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

func topElem(name string) string {
	name = strings.TrimPrefix(name, "./")
	i := strings.IndexByte(name, '/')
	if i > 0 {
		return name[:i]
	}
	return name
}

func (fv *fsview) pathJoin(dir, fname string) string {
	fv.pathbuf.Reset()
	if dir == "" || dir == "." {
		return fname
	}
	if strings.HasPrefix(fname, ".") {
		// e.g. "./foo.h", "../foo/bar.h"
		return path.Join(dir, fname)
	}
	// no path.Clean
	fv.pathbuf.WriteString(dir)
	fv.pathbuf.WriteByte('/')
	fv.pathbuf.WriteString(fname)
	return fv.pathbuf.String()
}
