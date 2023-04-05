// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fsutils

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"time"
)

type FileData struct {
	Name    string
	Size    int64
	Mode    fs.FileMode
	Symlink string

	entries []fs.DirEntry
}

func (d FileData) ToFSFile(r io.Reader) *file {
	return &file{
		data:   &d,
		Reader: r,
	}
}

type file struct {
	data *FileData
	io.Reader
}

func (f *file) Close() error {
	if c, ok := f.Reader.(io.ReadCloser); ok {
		return c.Close()
	}
	return nil
}
func (f *file) Stat() (fs.FileInfo, error) { return f, nil }
func (f *file) Name() string               { _, elem, _ := split(f.data.Name); return elem }
func (f *file) Size() int64                { return f.data.Size }
func (f *file) Mode() fs.FileMode          { return f.data.Mode }
func (f *file) ModTime() time.Time         { return time.Time{} }
func (f *file) IsDir() bool                { _, _, isDir := split(f.data.Name); return isDir }
func (f *file) Sys() any                   { return nil }
func (f *file) Type() fs.FileMode          { return f.Mode().Type() }
func (f *file) Info() (fs.FileInfo, error) { return f, nil }

func (f *file) GenerateParentDir() *file {
	if f.Name() == "." {
		return nil
	}
	dir, _, _ := split(f.data.Name)
	return FileData{
		Name:    dir + "/",
		Mode:    fs.ModePerm | fs.ModeDir,
		entries: []fs.DirEntry{f},
	}.ToFSFile(nil)
}

type DirEntries []fs.DirEntry

func (es DirEntries) Len() int           { return len(es) }
func (es DirEntries) Less(i, j int) bool { return es[i].Name() < es[j].Name() }
func (es DirEntries) Swap(i, j int)      { es[i], es[j] = es[j], es[i] }

// split splits the name into dir and elem as described in the
// comment in the FS struct above. isDir reports whether the
// final trailing slash was present, indicating that name is a directory.
func split(name string) (dir, elem string, isDir bool) {
	if name[len(name)-1] == '/' {
		isDir = true
		name = name[:len(name)-1]
	}
	i := len(name) - 1
	for i >= 0 && name[i] != '/' {
		i--
	}
	if i < 0 {
		return ".", name, isDir
	}
	return name[:i], name[i+1:], isDir
}

var _ fs.FS = &memFS{}

type memFS struct {
	Overlay fs.FS
	files   map[string]*file
}

func NewMemFS() *memFS {
	return &memFS{
		files: map[string]*file{
			".": FileData{Name: "./", Mode: fs.ModeDir | fs.ModePerm}.ToFSFile(nil),
		},
	}
}

func (mfs *memFS) store(f *file)                       { mfs.files[path.Clean(f.data.Name)] = f }
func (mfs *memFS) load(name string) (f *file, ok bool) { f, ok = mfs.files[path.Clean(name)]; return }
func (mfs *memFS) Add(f *file) error {
	if _, ok := mfs.load(f.Name()); ok {
		return fs.ErrExist
	}

	for f := f; f != nil; f = f.GenerateParentDir() {
		if dir, ok := mfs.load(f.Name()); ok {
			info, err := dir.Stat()
			if err != nil {
				return fmt.Errorf("failed to stat %s: %w", f.Name(), err)
			}
			if !info.IsDir() {
				return fmt.Errorf("failed to create directory: %s already existed", f.Name())
			}

			dir.data.entries = append(dir.data.entries, f.data.entries...)

			// If the current dir exists, all its parent dirs should have been added.
			break
		}

		mfs.store(f)
	}

	return nil
}

func (mfs *memFS) Open(name string) (fs.File, error) {
	if mfs.Overlay != nil {
		f, err := mfs.Overlay.Open(name)
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			return f, err
		}
	}

	f, ok := mfs.load(name)
	if !ok {
		return nil, fs.ErrNotExist
	}

	if s, ok := f.Reader.(io.Seeker); ok {
		if _, err := s.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
	}
	return f, nil
}

func (mfs *memFS) ReadDir(name string) (entries []fs.DirEntry, err error) {
	if mfs.Overlay != nil {
		entries, err = fs.ReadDir(mfs.Overlay, name)
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			return
		}
		err = nil
	}

	f, ok := mfs.load(name)
	if !ok || !f.IsDir() {
		return nil, fs.ErrNotExist
	}
	entries = append(entries, f.data.entries...)
	sort.Sort(DirEntries(entries))
	return
}

func (mfs *memFS) ReadLink(name string) (src string, err error) {
	if rfs, ok := mfs.Overlay.(ReadLinkFS); ok {
		src, err = rfs.ReadLink(name)
		if err == nil || !errors.Is(err, fs.ErrNotExist) {
			return
		}
		err = nil
	}

	f, ok := mfs.load(name)
	if !ok || f.Mode().Type() != fs.ModeSymlink {
		return "", fs.ErrNotExist
	}
	return f.data.Symlink, nil
}
