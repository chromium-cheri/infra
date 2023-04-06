// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package builtins

import (
	"archive/tar"
	"fmt"
	"hash"
	"io"
	"io/fs"

	"infra/libs/cipkg/fsutils"
)

func getHashFromFS(src fs.FS, follow_symlinks bool, h hash.Hash) error {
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
		case d.Type() == fs.ModeSymlink && !follow_symlinks:
			src, ok := src.(fsutils.ReadLinkFS)
			if !ok {
				return fmt.Errorf("not a ReadLinkFS: %s", name)
			}
			target, err := src.ReadLink(name)
			if err != nil {
				return fmt.Errorf("failed to read link: %s: %w", name, err)
			}
			if err := tw.WriteHeader(&tar.Header{
				Typeflag: tar.TypeSymlink,
				Name:     name,
				Mode:     int64(info.Mode()),
				Linkname: target,
			}); err != nil {
				return fmt.Errorf("failed to write header: %s: %w", name, err)
			}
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
