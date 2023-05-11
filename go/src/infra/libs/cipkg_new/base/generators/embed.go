// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package generators

import (
	"archive/tar"
	"crypto"
	"embed"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"path"

	"infra/libs/cipkg_new/base/actions"
	"infra/libs/cipkg_new/core"
)

type EmbeddedFiles struct {
	Metadata *core.Action_Metadata

	ref string
	dir string
	efs embed.FS

	modeOverride func(info fs.FileInfo) (fs.FileMode, error)
}

func InitEmbeddedFS(metadata *core.Action_Metadata, e embed.FS) *EmbeddedFiles {
	h := crypto.SHA256.New()
	if err := getHashFromFS(e, h); err != nil {
		// Embedded files are frozen after build. Panic since this is more like a
		// build failure.
		panic(err)
	}
	ref := fmt.Sprintf("%x", h.Sum(nil))
	actions.RegisterEmbed(ref, e)
	return &EmbeddedFiles{
		ref: ref,
		dir: "/",
		efs: e,
	}
}

func (e *EmbeddedFiles) Generate(ctx *Context) (*core.Action, error) {
	files := make(map[string]*core.Action_FilesCopy_File)
	if err := fs.WalkDir(e.efs, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		mode := fs.FileMode(0o666)
		if e.modeOverride != nil {
			info, err := d.Info()
			if err != nil {
				return err
			}
			if mode, err = e.modeOverride(info); err != nil {
				return err
			}
		}
		files[name] = &core.Action_FilesCopy_File{
			Content: &core.Action_FilesCopy_File_Ref{
				Ref: fmt.Sprintf("embed://%s", path.Join(e.ref, name)),
			},
			Mode: uint32(mode),
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return &core.Action{
		Metadata: e.Metadata,
		Deps:     []*core.Action_Dependency{actions.ReexecDependency()},
		Spec: &core.Action_Copy{
			Copy: &core.Action_FilesCopy{Files: files},
		},
	}, nil
}

func (e *EmbeddedFiles) SubDir(dir string) *EmbeddedFiles {
	ret := *e
	ret.dir = path.Join(e.dir, dir)
	return &ret
}

func (e *EmbeddedFiles) WithModeOverride(f func(info fs.FileInfo) (fs.FileMode, error)) *EmbeddedFiles {
	ret := *e
	ret.modeOverride = f
	return &ret
}

func getHashFromFS(src embed.FS, h hash.Hash) error {
	// Tar is used for calculating hash from files - including metadata - in a
	// simple way.
	tw := tar.NewWriter(h)
	defer tw.Close()

	return fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		info, err := fs.Stat(src, name)
		if err != nil {
			return fmt.Errorf("failed to stat file: %s: %w", name, err)
		}

		switch {
		case d.Type() == fs.ModeSymlink:
			return fmt.Errorf("symlink not supported in embed fs: %s", name)
		case d.Type() == fs.ModeDir:
			if err := tw.WriteHeader(&tar.Header{
				Typeflag: tar.TypeDir,
				Name:     name,
				Mode:     int64(info.Mode()),
			}); err != nil {
				return fmt.Errorf("failed to write header: %s: %w", name, err)
			}
		default: // Regular File
			if err := tw.WriteHeader(&tar.Header{
				Typeflag: tar.TypeReg,
				Name:     name,
				Mode:     int64(info.Mode()),
				Size:     info.Size(),
			}); err != nil {
				return fmt.Errorf("failed to write header: %s: %w", name, err)
			}
			f, err := src.Open(name)
			if err != nil {
				return fmt.Errorf("failed to open file: %s: %w", name, err)
			}
			defer f.Close()
			if _, err := io.Copy(tw, f); err != nil {
				return fmt.Errorf("failed to write file: %s: %w", name, err)
			}
		}
		return nil
	})
}
