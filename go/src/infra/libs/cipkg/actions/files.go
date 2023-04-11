// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package actions

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"sync"

	"infra/libs/cipkg/actions/internal"
	"infra/libs/cipkg/fsutils"

	"github.com/spf13/afero"
)

// Files is the action of copying files from outside of the system. An fs.FS
// must be registered using StoreOutput(...) before executing the action.
// Register is responsible for updating FixedOutput to represent any change in
// outputs.
type Files struct {
	FollowSymlinks bool

	Inputs []string

	FixedOutput string
}

func (f *Files) GetInputs() []string { return f.Inputs }
func (f *Files) toDerivation() Derivation {
	return newDerivation(&internal.Derivation{
		Action: &internal.Derivation_Files{
			Files: &internal.FilesAction{
				FollowSymlinks: f.FollowSymlinks,
				FixedOutput:    f.FixedOutput,
			},
		},
		Inputs: f.Inputs,
	})
}

type targetFSKey string

const TargetFSKey = targetFSKey("aferoFilesystem")

func executeFiles(ctx *ExecutionContext, raw *internal.FilesAction) error {
	var dstFS afero.Fs
	if v := ctx.Value(TargetFSKey); v == nil {
		dstFS = afero.NewOsFs()
	} else {
		dstFS = v.(afero.Fs)
	}

	src := getOutput(raw.FixedOutput)
	if src == nil {
		return fmt.Errorf("fixed output not found")
	}

	return fs.WalkDir(src, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		dst := filepath.Join(ctx.OutputDir, name)
		fmt.Fprintf(ctx.Stdout, "copying %s -> %s\n", name, dst)

		var cerr error
		err = func() error {
			switch {
			case d.Type() == fs.ModeSymlink && !raw.FollowSymlinks:
				src, ok := src.(fsutils.ReadLinkFS)
				if !ok {
					return fmt.Errorf("not a ReadLinkFS: %s", name)
				}
				target, err := src.ReadLink(name)
				if err != nil {
					return fmt.Errorf("failed to read link: %s: %w", name, err)
				}
				target = filepath.FromSlash(target)

				linkFunc := dstFS.(afero.Symlinker).SymlinkIfPossible
				if _, ok := dstFS.(*afero.OsFs); ok {
					// We have a different os symlink implementation for windows.
					linkFunc = symlink
				}
				if err := linkFunc(target, dst); err != nil {
					return fmt.Errorf("failed to create symlink: %s -> %s: %w", dst, target, err)
				}
			case d.Type() == fs.ModeDir:
				if err := dstFS.MkdirAll(dst, fs.ModePerm); err != nil {
					return fmt.Errorf("failed to create dir: %s: %w", dst, err)
				}
				return nil
			default: // Regular File
				// Copy file content
				dstFile, err := dstFS.Create(dst)
				if err != nil {
					return fmt.Errorf("failed to create dst file: %s: %w", dst, err)
				}
				defer func() { cerr = errors.Join(cerr, dstFile.Close()) }()

				srcFile, err := src.Open(name)
				if err != nil {
					return fmt.Errorf("failed to open src file: %s: %w", dst, err)
				}
				defer func() { cerr = errors.Join(cerr, srcFile.Close()) }()

				if _, err := io.Copy(dstFile, srcFile); err != nil {
					return fmt.Errorf("failed to copy file: %s: %w", dst, err)
				}

				// Change file mode
				info, err := fs.Stat(src, name)
				if err != nil {
					return fmt.Errorf("failed to get file mode: %s: %w", name, err)
				}
				if err := dstFS.Chmod(dst, info.Mode()); err != nil {
					return fmt.Errorf("failed to change file mode: %s: %w", dst, err)
				}
			}
			return nil
		}()

		return errors.Join(err, cerr)
	})
}

var outputs sync.Map

// StoreOutput(...) registers output filesystem with the fixed string, which will
// be later retrieved when corresponding Files action executed.
func StoreOutput(fixed string, out fs.FS) {
	outputs.LoadOrStore(fixed, out)
}

func getOutput(fixed string) fs.FS {
	out, ok := outputs.Load(fixed)
	if !ok {
		return nil
	}
	return out.(fs.FS)
}
