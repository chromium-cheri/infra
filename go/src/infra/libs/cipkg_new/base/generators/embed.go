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
	"path/filepath"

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

// InitEmbeddedFS regists the embed.FS to copy executor and returns the
// corresponding generator.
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
		Metadata: metadata,

		ref: ref,
		dir: ".",
		efs: e,
	}
}

func (e *EmbeddedFiles) Generate(ctx *Context) (*core.Action, error) {
	efs, err := fs.Sub(e.efs, e.dir)
	if err != nil {
		return nil, err
	}

	files := make(map[string]*core.Action_FilesCopy_Source)
	if err := fs.WalkDir(efs, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if name == "." {
			return fmt.Errorf("root dir can't be file.")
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

		files[filepath.FromSlash(name)] = &core.Action_FilesCopy_Source{
			Content: &core.Action_FilesCopy_Source_Embed_{
				Embed: &core.Action_FilesCopy_Source_Embed{Ref: e.ref, Path: path.Join(e.dir, name)},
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

// SubDir returns a generator copies files in the sub directory of the source.
func (e *EmbeddedFiles) SubDir(dir string) *EmbeddedFiles {
	ret := *e
	ret.dir = path.Join(e.dir, dir)
	return &ret
}

// WithModeOverride overrides file modes while copying.
func (e *EmbeddedFiles) WithModeOverride(f func(info fs.FileInfo) (fs.FileMode, error)) *EmbeddedFiles {
	ret := *e
	ret.modeOverride = f
	return &ret
}

func getHashFromFS(src fs.FS, h hash.Hash) error {
	// Tar is used for calculating hash from files - including metadata - in a
	// simple way.
	tw := tar.NewWriter(h)
	defer tw.Close()

	return fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		var info fs.FileInfo
		// Resolve symlink
		if d.Type() == fs.ModeSymlink {
			f, err := src.Open(name)
			if err != nil {
				return fmt.Errorf("failed to open file: %s: %w", name, err)
			}
			defer f.Close()
			if info, err = f.Stat(); err != nil {
				return fmt.Errorf("failed to stat file: %s: %w", name, err)
			}
		} else {
			if info, err = fs.Stat(src, name); err != nil {
				return fmt.Errorf("failed to stat file: %s: %w", name, err)
			}
		}

		switch info.Mode().Type() {
		case fs.ModeSymlink:
			return fmt.Errorf("unexpected symlink: %s", name)
		case fs.ModeDir:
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
