// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hashfs

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	log "github.com/golang/glog"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/proto"

	"infra/build/siso/hashfs/osfs"
	pb "infra/build/siso/hashfs/proto"
	"infra/build/siso/o11y/clog"
	"infra/build/siso/reapi/digest"
	"infra/build/siso/toolsupport/cogutil"
)

const defaultStateFile = ".siso_fs_state"

const zipComment = ".siso_fs_state v0"

// OutputLocalFunc returns true if given fname needs to be on local disk.
type OutputLocalFunc func(context.Context, string) bool

// IgnoreFunc returns true if given fname should be ignored in hashfs.
type IgnoreFunc func(context.Context, string) bool

// Option is an option for HashFS.
type Option struct {
	StateFile   string
	DataSource  DataSource
	OutputLocal OutputLocalFunc
	Ignore      IgnoreFunc
	OSFSOption  osfs.Option
	CogFS       *cogutil.Client
}

// RegisterFlags registers flags for the option.
func (o *Option) RegisterFlags(flagSet *flag.FlagSet) {
	flagSet.StringVar(&o.StateFile, "fs_state", defaultStateFile, "fs state filename")
	o.OSFSOption.RegisterFlags(flagSet)
}

// DataSource is an interface to get digest source for digest and its name.
type DataSource interface {
	Source(digest.Digest, string) digest.Source
}

func loadZip(ctx context.Context, fname string) (*pb.State, error) {
	started := time.Now()
	zf, err := zip.OpenReader(fname)
	if err != nil {
		return nil, err
	}
	if zf.Comment != zipComment {
		return nil, fmt.Errorf("unexpected zip comment=%q; want=%q", zf.Comment, zipComment)
	}
	var n int
	for _, f := range zf.File {
		if f.Name == "mtimes" {
			n = int(f.UncompressedSize64 / (8 * 2))
			break
		}
	}
	if n == 0 {
		return nil, fmt.Errorf("no mtimes in %s", fname)
	}

	type entryState struct {
		// in mtimes
		mtime       int64
		updatedTime int64

		// in fnames
		fname string

		// in digests
		d digest.Digest

		// in cmdhashs
		cmdHash []byte

		// in actions
		action digest.Digest
	}
	entries := make([]entryState, n)
	state := &pb.State{}

	loadBuf := func(name string) ([]byte, error) {
		f, err := zf.Open(name)
		if err != nil {
			return nil, err
		}
		st, err := f.Stat()
		if err != nil {
			return nil, err
		}
		buf := make([]byte, st.Size())
		_, err = io.ReadFull(f, buf)
		return buf, err
	}

	eg, ctx := errgroup.WithContext(ctx)
	eg.Go(func() (err error) {
		started := time.Now()
		defer func() {
			clog.Infof(ctx, "load fnames in %s: %v", time.Since(started), err)
		}()
		buf, err := loadBuf("fnames")
		if err != nil {
			return err
		}
		i := 0
		for len(buf) > 0 && i < len(entries) {
			fname := buf
			e := bytes.IndexByte(fname, 0)
			if e >= 0 {
				fname = fname[:e]
			}
			entries[i].fname = string(fname)
			i++
			buf = buf[e+1:]
		}
		return nil
	})
	eg.Go(func() (err error) {
		started := time.Now()
		defer func() {
			clog.Infof(ctx, "load mtimes in %s: %v", time.Since(started), err)
		}()
		buf, err := loadBuf("mtimes")
		if err != nil {
			return err
		}
		i := 0
		for len(buf) > 0 && i < len(entries) {
			mtime := binary.LittleEndian.Uint64(buf)
			entries[i].mtime = int64(mtime)
			updatedTime := binary.LittleEndian.Uint64(buf[8:])
			entries[i].updatedTime = int64(updatedTime)
			i++
			buf = buf[16:]
		}
		return nil
	})
	eg.Go(func() (err error) {
		started := time.Now()
		defer func() {
			clog.Infof(ctx, "load digests in %s: %v", time.Since(started), err)
		}()
		buf, err := loadBuf("digests")
		if err != nil {
			return err
		}
		i := 0
		for len(buf) > 0 && i < len(entries) {
			dstr := buf
			e := bytes.IndexByte(dstr, 0)
			if e < 0 {
				break
			}
			if e == 0 {
				buf = buf[1:]
				i++
				continue
			}
			hash := string(dstr[:e])
			sizeBytes := binary.LittleEndian.Uint64(dstr[e+1:])
			entries[i].d = digest.Digest{
				Hash:      hash,
				SizeBytes: int64(sizeBytes),
			}
			i++
			buf = buf[e+9:]
		}
		return nil
	})
	eg.Go(func() (err error) {
		started := time.Now()
		defer func() {
			clog.Infof(ctx, "load actions in %s: %v", time.Since(started), err)
		}()
		buf, err := loadBuf("actions")
		if err != nil {
			return err
		}
		i := 0
		for len(buf) > 0 && i < len(entries) {
			dstr := buf
			e := bytes.IndexByte(dstr, 0)
			if e < 0 {
				break
			}
			if e == 0 {
				buf = buf[1:]
				i++
				continue
			}
			hash := string(dstr[:e])
			sizeBytes := binary.LittleEndian.Uint64(dstr[e+1:])
			entries[i].action = digest.Digest{
				Hash:      hash,
				SizeBytes: int64(sizeBytes),
			}
			i++
			buf = buf[e+9:]
		}
		return nil
	})
	eg.Go(func() (err error) {
		started := time.Now()
		defer func() {
			clog.Infof(ctx, "load cmdhashs in %s: %v", time.Since(started), err)
		}()
		buf, err := loadBuf("cmdhashs")
		if err != nil {
			return err
		}
		i := 0
		for len(buf) > 0 && i < len(entries) {
			hstr := buf
			e := bytes.IndexByte(hstr, 0)
			if e >= 0 {
				hstr = hstr[:e]
			}
			h, err := base64.RawStdEncoding.DecodeString(string(hstr))
			if err != nil {
				return err
			}
			entries[i].cmdHash = h
			i++
			buf = buf[e+1:]
		}
		return nil
	})
	eg.Go(func() (err error) {
		started := time.Now()
		defer func() {
			clog.Infof(ctx, "load attrs in %s: %v", time.Since(started), err)
		}()
		buf, err := loadBuf("attrs")
		if err != nil {
			return err
		}
		err = proto.Unmarshal(buf, state)
		if err != nil {
			return err
		}
		return nil
	})
	err = eg.Wait()
	if err != nil {
		return nil, err
	}
	if n != len(state.Entries) {
		return nil, fmt.Errorf("mismatch n=%d entries=%d", n, len(state.Entries))
	}
	for i, ent := range entries {
		state.Entries[i].Name = ent.fname
		state.Entries[i].Id = &pb.FileID{ModTime: ent.mtime}
		if !ent.d.IsZero() {
			state.Entries[i].Digest = &pb.Digest{Hash: ent.d.Hash, SizeBytes: ent.d.SizeBytes}
		}
		state.Entries[i].CmdHash = ent.cmdHash
		if !ent.action.IsZero() {
			state.Entries[i].Action = &pb.Digest{Hash: ent.action.Hash, SizeBytes: ent.action.SizeBytes}
		}
		state.Entries[i].UpdatedTime = ent.updatedTime
	}
	clog.Infof(ctx, "load zip %s %d in %s", fname, n, time.Since(started))
	return state, nil
}

func loadFile(ctx context.Context, fname string) ([]byte, error) {
	b, err := os.ReadFile(fname)
	if err != nil {
		return nil, err
	}
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	b, err = io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	err = r.Close()
	if err != nil {
		return nil, err
	}
	return b, nil
}

// Load loads a HashFS's state.
func Load(ctx context.Context, fname string) (*pb.State, error) {
	st, err := loadZip(ctx, fname)
	if err == nil {
		return st, nil
	}
	clog.Warningf(ctx, "failed to load zip %s: %v", fname, err)
	b, err := loadFile(ctx, fname)
	if err != nil {
		return nil, err
	}
	state := &pb.State{}
	err = proto.Unmarshal(b, state)
	if err != nil {
		return nil, err
	}
	return state, nil
}

type entryStateType int

const (
	entryNoLocal entryStateType = iota
	entryBeforeLocal
	entryEqLocal
	entryAfterLocal
)

func toDigest(d *pb.Digest) digest.Digest {
	if d == nil {
		return digest.Digest{}
	}
	return digest.Digest{
		Hash:      d.Hash,
		SizeBytes: d.SizeBytes,
	}
}

func fromDigest(d digest.Digest) *pb.Digest {
	if d.IsZero() {
		return nil
	}
	return &pb.Digest{
		Hash:      d.Hash,
		SizeBytes: d.SizeBytes,
	}
}

// SetState sets states to the HashFS.
func (hfs *HashFS) SetState(ctx context.Context, state *pb.State) error {
	start := time.Now()
	outputLocal := hfs.opt.OutputLocal
	var neq, nnew, nnotexist, nfail, ninvalidate atomic.Int64
	var dirty atomic.Bool
	eg, gctx := errgroup.WithContext(ctx)
	eg.SetLimit(runtime.NumCPU())
	dirs := make([]*entry, len(state.Entries))
	entries := make([]*entry, len(state.Entries))
	prevGenerated := make([]bool, len(state.Entries))
	for i, ent := range state.Entries {
		i, ent := i, ent
		eg.Go(func() error {
			if i%1000 == 0 {
				select {
				case <-gctx.Done():
					err := context.Cause(gctx)
					clog.Errorf(gctx, "interrupted in fs.SetState: %v", err)
					return err
				default:
				}
			}
			// If cmdhash is not set, the file is a source input, not a generated output file.
			// In that case, we leave `h` empty, so we can skip this file in case it is missing
			// on disk.
			h := ent.CmdHash
			if runtime.GOOS == "windows" {
				ent.Name = strings.TrimPrefix(ent.Name, `\`)
			}
			ent.Name = filepath.ToSlash(ent.Name)
			if hfs.opt.Ignore(ctx, ent.Name) {
				clog.Infof(ctx, "ignore %s", ent.Name)
				return nil
			}
			fi, err := os.Lstat(ent.Name)
			if errors.Is(err, os.ErrNotExist) {
				if log.V(1) {
					clog.Infof(gctx, "not exist %s", ent.Name)
				}
				nnotexist.Add(1)
				if len(h) == 0 {
					clog.Infof(gctx, "not exist with no cmdhash: %s", ent.Name)
					return nil
				}
				if outputLocal(ctx, ent.Name) {
					// command output file that is needed on the disk doesn't exist on the disk.
					// need to forget to trigger steps for the output. b/298523549
					clog.Warningf(gctx, "not exist output-needed file: %s", ent.Name)
					return nil
				}

				e, _ := newStateEntry(ent, time.Time{}, hfs.opt.DataSource, hfs.OS)
				e.cmdhash = h
				e.action = toDigest(ent.Action)
				entries[i] = e
				return nil
			}
			if err != nil {
				clog.Warningf(gctx, "Failed to stat %s: %v", ent.Name, err)
				nfail.Add(1)
				dirty.Store(true)
				return nil
			}
			e, et := newStateEntry(ent, fi.ModTime(), hfs.opt.DataSource, hfs.OS)
			e.cmdhash = h
			e.action = toDigest(ent.Action)
			ftype := "file"
			if e.d.IsZero() && e.target == "" {
				ftype = "dir"
				if len(e.cmdhash) == 0 {
					clog.Infof(gctx, "ignore %s %s", ftype, ent.Name)
					return nil
				}
			} else if e.d.IsZero() && e.target != "" {
				ftype = "symlink"
			} else if !e.d.IsZero() && len(h) > 0 && et != entryEqLocal && !dirty.Load() {
				// mtime differ for generated file?
				// check digest is the same and fix mtime if it matches.
				// don't reconcile for source (non-generated file),
				// as user may want to trigger build by touch.
				src := hfs.OS.FileSource(ent.Name, fi.Size())
				data, err := localDigest(ctx, src, ent.Name)
				if err == nil && data.Digest() == e.d {
					et = entryEqLocal
					err = hfs.OS.Chtimes(ctx, ent.Name, time.Now(), e.mtime)
					clog.Infof(ctx, "reconcile mtime %s %v -> %v: %v", ent.Name, fi.ModTime(), e.mtime, err)
				} else {
					clog.Warningf(ctx, "failed to reconcile mtime %s digest %s(state) != %s(local) err: %v", ent.Name, e.d, data.Digest(), err)
				}
			}
			switch et {
			case entryNoLocal:
				// it should not happen since we already checked it in `if errors.Is(err, os.ErrNotExist)` above.
				nnotexist.Add(1)
				dirty.Store(true)
				if len(h) == 0 {
					// file is a source input, not generated
					return nil
				}
				if outputLocal(ctx, ent.Name) {
					// file is a output file and needed on the disk
					return nil
				}

				clog.Infof(gctx, "not exist %s %s cmdhash:%s", ftype, ent.Name, base64.StdEncoding.EncodeToString(e.cmdhash))
			case entryBeforeLocal:
				ninvalidate.Add(1)
				dirty.Store(true)
				clog.Warningf(gctx, "invalidate %s %s: state:%s disk:%s", ftype, ent.Name, e.mtime, fi.ModTime())
				return nil
			case entryEqLocal:
				neq.Add(1)
				if log.V(1) {
					clog.Infof(gctx, "equal local %s %s: %s", ftype, ent.Name, e.mtime)
				}
			case entryAfterLocal:
				nnew.Add(1)
				dirty.Store(true)
				if len(h) == 0 {
					return nil
				}
				clog.Infof(gctx, "old local %s %s: state:%s disk:%s cmdhash:%s", ftype, ent.Name, e.mtime, fi.ModTime(), base64.StdEncoding.EncodeToString(e.cmdhash))
			}
			if log.V(1) {
				clog.Infof(gctx, "set state %s: d:%s %s s:%s m:%s cmdhash:%s action:%s", ent.Name, e.d, e.mode, e.target, e.mtime, base64.StdEncoding.EncodeToString(e.cmdhash), e.action)
			}
			if ftype == "dir" {
				dirs[i] = e
			} else {
				entries[i] = e
			}
			if len(e.cmdhash) > 0 {
				// records generated files found in the loaded .siso_fs_state into previouslyGeneratedFiles.
				prevGenerated[i] = true
			}
			return err
		})
	}
	err := eg.Wait()
	if err != nil {
		return err
	}
	for i, ent := range state.Entries {
		if prevGenerated[i] {
			hfs.previouslyGeneratedFiles = append(hfs.previouslyGeneratedFiles, ent.Name)
		}
	}
	hfs.setStateCh = make(chan error, 1)
	// store in background.
	go func() {
		defer close(hfs.setStateCh)
		// name is sorted in state.Entries.

		// store dir early.
		// otherwise, flaky confirm no-op failure
		// for step that outputs dir and dir/file.
		// i.e. if dir/file is stored before dir,
		// dir/file's cmdhash etc will be lost.
		for i, ent := range state.Entries {
			e := dirs[i]
			if e == nil {
				continue
			}
			_, err := hfs.directory.store(ctx, ent.Name, e)
			if err != nil {
				hfs.setStateCh <- fmt.Errorf("failed to store dir %s: %w", ent.Name, err)
				return
			}
		}
		for i, ent := range state.Entries {
			e := entries[i]
			if e == nil {
				continue
			}
			_, err := hfs.directory.store(ctx, ent.Name, e)
			if err != nil {
				hfs.setStateCh <- fmt.Errorf("failed to store file %s: %w", ent.Name, err)
				return
			}
		}
		hfs.setStateCh <- nil
	}()
	hfs.clean.Store(nnew.Load() == 0 && nnotexist.Load() == 0 && nfail.Load() == 0 && ninvalidate.Load() == 0)
	clog.Infof(ctx, "set state done: clean:%t eq:%d new:%d not-exist:%d fail:%d invalidate:%d: %s", hfs.clean.Load(), neq.Load(), nnew.Load(), nnotexist.Load(), nfail.Load(), ninvalidate.Load(), time.Since(start))
	return nil
}

func newStateEntry(ent *pb.Entry, ftime time.Time, dataSource DataSource, osfs *osfs.OSFS) (*entry, entryStateType) {
	lready := make(chan bool, 1)
	entTime := time.Unix(0, ent.Id.ModTime)
	var entType entryStateType
	switch {
	case ftime.IsZero():
		// local doesn't exist
		entType = entryNoLocal
		lready <- true
	case entTime.Before(ftime):
		entType = entryBeforeLocal
		close(lready)
	case entTime.Equal(ftime):
		entType = entryEqLocal
		close(lready)
	case entTime.After(ftime):
		entType = entryAfterLocal
		lready <- true
	}
	mode := fs.FileMode(0644)
	if ent.IsExecutable {
		mode |= 0111
	}
	var dir *directory
	var src digest.Source
	entDigest := toDigest(ent.Digest)
	if !entDigest.IsZero() {
		if entType == entryEqLocal {
			src = osfs.FileSource(ent.Name, entDigest.SizeBytes)
		} else {
			// not the same as local, but digest is in state.
			// probably, exists in RBE side, or local cache.
			src = dataSource.Source(entDigest, ent.Name)
		}
	} else if ent.Target != "" {
		mode |= fs.ModeSymlink
	} else {
		dir = &directory{}
		mode |= fs.ModeDir
	}
	updatedTime := time.Unix(0, ent.UpdatedTime)
	if updatedTime.Before(entTime) {
		updatedTime = entTime
	}
	e := &entry{
		lready:      lready,
		size:        entDigest.SizeBytes,
		mtime:       entTime,
		mode:        mode,
		updatedTime: updatedTime,
		target:      ent.Target,
		src:         src,
		d:           entDigest,
		directory:   dir,
	}
	return e, entType
}

func saveZip(ctx context.Context, fname string, state *pb.State) (retErr error) {
	f, err := os.CreateTemp(filepath.Dir(fname), filepath.Base(fname)+".*")
	if err != nil {
		return err
	}
	defer func() {
		if retErr != nil {
			_ = os.Remove(f.Name())
		}
	}()
	clog.Infof(ctx, "save fs_state %d entries in temp %s", len(state.Entries), f.Name())
	zw := zip.NewWriter(f)
	zw.SetComment(zipComment)
	fnames := make([]string, len(state.Entries))
	type mtimeEntry struct {
		mtime       int64
		updatedTime int64
	}
	mtimes := make([]mtimeEntry, len(state.Entries))
	digests := make([]*pb.Digest, len(state.Entries))
	cmdhashs := make([]string, len(state.Entries))
	actions := make([]*pb.Digest, len(state.Entries))

	attrs := &pb.State{
		Entries: make([]*pb.Entry, len(state.Entries)),
	}
	for i, ent := range state.Entries {
		fnames[i] = ent.Name
		mtimes[i].mtime = ent.Id.GetModTime()
		mtimes[i].updatedTime = ent.UpdatedTime
		digests[i] = ent.Digest
		cmdhashs[i] = base64.RawStdEncoding.EncodeToString(ent.CmdHash)
		actions[i] = ent.Action

		attr := proto.Clone(ent).(*pb.Entry)
		attr.Name = ""
		attr.Id = nil
		attr.Digest = nil
		attr.CmdHash = nil
		attr.Action = nil
		attr.UpdatedTime = 0
		attrs.Entries[i] = attr
	}

	createStrs := func(name string, data []string) error {
		fw, err := zw.Create(name)
		if err != nil {
			f.Close()
			return err
		}
		_, err = fw.Write([]byte(strings.Join(data, "\000")))
		if err != nil {
			f.Close()
			return err
		}
		return nil
	}
	createDigests := func(name string, data []*pb.Digest) error {
		fw, err := zw.Create(name)
		if err != nil {
			f.Close()
			return err
		}

		for _, d := range data {
			if d == nil {
				_, err = fw.Write([]byte("\000"))
				if err != nil {
					f.Close()
					return err
				}
				continue
			}
			_, err = fw.Write([]byte(d.Hash + "\000"))
			if err != nil {
				f.Close()
				return err
			}
			err = binary.Write(fw, binary.LittleEndian, d.SizeBytes)
			if err != nil {
				f.Close()
				return err
			}
		}
		return nil
	}

	err = createStrs("fnames", fnames)
	if err != nil {
		return err
	}

	fw, err := zw.Create("mtimes")
	if err != nil {
		f.Close()
		return err
	}
	for _, ent := range mtimes {
		err = binary.Write(fw, binary.LittleEndian, ent.mtime)
		if err != nil {
			f.Close()
			return err
		}
		err = binary.Write(fw, binary.LittleEndian, ent.updatedTime)
		if err != nil {
			f.Close()
			return err
		}
	}

	err = createDigests("digests", digests)
	if err != nil {
		return err
	}

	err = createStrs("cmdhashs", cmdhashs)
	if err != nil {
		return err
	}

	err = createDigests("actions", actions)
	if err != nil {
		return err
	}

	buf, err := proto.Marshal(attrs)
	if err != nil {
		f.Close()
		return err
	}
	fw, err = zw.Create("attrs")
	if err != nil {
		f.Close()
		return err
	}
	_, err = fw.Write(buf)
	if err != nil {
		f.Close()
		return err
	}
	err = zw.Close()
	if err != nil {
		f.Close()
		return err
	}
	err = f.Close()
	if err != nil {
		return err
	}
	// save old state in *.0
	ofname := fname + ".0"
	if err := os.Remove(ofname); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.Rename(fname, ofname); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	err = os.Rename(f.Name(), fname)
	clog.Infof(ctx, "replace %s: %v", fname, err)
	return err
}

// Save persists state in fname.
func Save(ctx context.Context, fname string, state *pb.State) error {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		// state is broken?? panic in proto.Marshal b/323265794
		// use glog, not cloud logging
		// because siso terminates before cloud logging entries
		// are uploaded.
		log.Errorf("panic: %v; state: %d entries", r, len(state.Entries))
		/*
			for i, ent := range state.Entries {
				err := func(ent *pb.Entry) (err error) {
					defer func() {
						r := recover()
						if r != nil {
							err = fmt.Errorf("panic in marshal: %v", r)
						}
					}()
					_, err = proto.Marshal(ent)
					return err
				}(ent)
				log.Errorf("entries[%d] = %v: %v", i, ent, err)
			}
		*/
		log.Flush()
		panic(r)
	}()
	err := saveZip(ctx, fname, state)
	if err != nil {
		return err
	}
	// Journal data are already included in state.
	// Remove journal file as it is not needed to reconcile in next build.
	err = os.Remove(fname + ".journal")
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// State returns a State of the HashFS.
func (hfs *HashFS) State(ctx context.Context) *pb.State {
	state := &pb.State{}
	type d struct {
		name string
		dir  *directory
	}
	var dirs []d
	dirs = append(dirs, d{name: "/", dir: hfs.directory})
	for len(dirs) > 0 {
		dir := dirs[0]
		dirs = dirs[1:]
		var names []string
		if log.V(1) {
			clog.Infof(ctx, "state dir=%s dirs=%d", dir.name, len(dirs))
		}
		// TODO(b/254182269): need mutex here?
		dir.dir.m.Range(func(k, _ any) bool {
			name := filepath.Join(dir.name, k.(string))
			names = append(names, name)
			return true
		})
		sort.Strings(names)
		if log.V(1) {
			clog.Infof(ctx, "state dir=%s -> %q", dir.name, names)
		}
		for _, name := range names {
			v, ok := dir.dir.m.Load(filepath.Base(name))
			if !ok {
				clog.Errorf(ctx, "dir:%s name:%s entries:%v", dir.name, name, dir.dir)
				continue
			}
			e := v.(*entry)
			if e.err != nil {
				if log.V(1) {
					clog.Infof(ctx, "ignore %s: err:%v", name, e.err)
				}
				continue
			}
			if runtime.GOOS == "windows" {
				name = strings.TrimPrefix(name, `\`)
				if len(name) == 2 && name[1] == ':' {
					name += `\`
				}
			}
			if e.directory != nil {
				// TODO(b/253541407): record mtime for other directory?
				dirs = append(dirs, d{name: name, dir: e.directory})
			}
			if e.mtime.IsZero() {
				if len(e.cmdhash) > 0 {
					clog.Warningf(ctx, "wrong entry for %s: mtime is zero, but cmdhash set %s", name, e.cmdhash)
				} else if log.V(1) {
					clog.Infof(ctx, "ignore %s: no mtime", name)
				}
				continue
			}
			if len(e.cmdhash) > 0 {
				// need to record the entry for incremental build
				if e.directory == nil && e.target == "" && e.d.IsZero() {
					// digest is not calculated yet?
					if e.src == nil {
						clog.Warningf(ctx, "wrong entry for %s?", name)
					} else {
						err := e.compute(ctx, name)
						if err != nil {
							clog.Warningf(ctx, "failed to calculate digest for %s: %v", name, err)
						}
					}
				}
			}
			if !e.d.IsZero() || e.target != "" {
				e.mu.Lock()
				state.Entries = append(state.Entries, &pb.Entry{
					Id: &pb.FileID{
						ModTime: e.mtime.UnixNano(),
					},
					Name:         name,
					Digest:       fromDigest(e.d),
					IsExecutable: e.mode&0111 != 0,
					Target:       e.target,
					CmdHash:      e.cmdhash,
					Action:       fromDigest(e.action),
					UpdatedTime:  e.updatedTime.UnixNano(),
				})
				e.mu.Unlock()
			} else if e.directory != nil && len(e.cmdhash) > 0 {
				// preserve dir for cmdhash
				e.mu.Lock()
				state.Entries = append(state.Entries, &pb.Entry{
					Id: &pb.FileID{
						ModTime: e.mtime.UnixNano(),
					},
					Name:        name,
					CmdHash:     e.cmdhash,
					Action:      fromDigest(e.action),
					UpdatedTime: e.updatedTime.UnixNano(),
				})
				e.mu.Unlock()
			} else if len(e.cmdhash) > 0 {
				clog.Warningf(ctx, "wrong entry for %s: cmdhash is set, but no digest?", name)
			}
		}
	}
	return state
}

func StateMap(s *pb.State) map[string]*pb.Entry {
	m := make(map[string]*pb.Entry)
	for _, e := range s.Entries {
		m[e.Name] = e
	}
	return m
}

func loadJournal(ctx context.Context, fname string, state *pb.State) bool {
	started := time.Now()
	b, err := os.ReadFile(fname)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			clog.Infof(ctx, "no fs state journal: %v", err)
		} else {
			clog.Warningf(ctx, "Failed to load journal: %v", err)
		}
		return false
	}
	var cnt int
	var broken bool
	m := StateMap(state)
	dec := json.NewDecoder(bytes.NewReader(b))
	for dec.More() {
		ent := &pb.Entry{}
		err := dec.Decode(&ent)
		if err != nil {
			clog.Warningf(ctx, "Failed to decode journal: %v", err)
			broken = true
			break
		}
		m[ent.Name] = ent
		if log.V(1) {
			clog.Infof(ctx, "from journal %s", ent.Name)
		}
		cnt++
	}
	if cnt == 0 {
		return false
	}
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	state.Entries = make([]*pb.Entry, 0, len(keys))
	for _, k := range keys {
		state.Entries = append(state.Entries, m[k])
	}
	clog.Infof(ctx, "reconcile from journal %d entries (broken=%t) in %s", cnt, broken, time.Since(started))
	return true
}

func (hfs *HashFS) journalEntry(ctx context.Context, fname string, e *entry) {
	if hfs.journal == nil {
		return
	}
	if e.digest().IsZero() {
		hfs.digester.compute(ctx, fname, e)
	}
	e.mu.Lock()
	ent := &pb.Entry{
		Id: &pb.FileID{
			ModTime: e.mtime.UnixNano(),
		},
		Name:         fname,
		Digest:       fromDigest(e.d),
		IsExecutable: e.mode&0111 != 0,
		Target:       e.target,
		CmdHash:      e.cmdhash,
		Action:       fromDigest(e.action),
		UpdatedTime:  e.updatedTime.UnixNano(),
	}
	e.mu.Unlock()
	enc := json.NewEncoder(hfs.journal)
	err := enc.Encode(ent)
	if err != nil {
		clog.Warningf(ctx, "Failed to journal entry %s: %v", fname, err)
	}
}
