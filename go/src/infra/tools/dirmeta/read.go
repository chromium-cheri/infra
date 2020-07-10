// Copyright 2020 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package dirmeta

import (
	"os"

	"path/filepath"

	"go.chromium.org/luci/common/errors"

	dirmetapb "infra/tools/dirmeta/proto"
)

// Filename is the standard name of the metadata file.
const Filename = "DIR_METADATA"

// ReadMetadata reads metadata from a given directory.
// See ReadMaping for a recursive version.
//
// Returns (nil, nil) if the metadata is not defined.
func ReadMetadata(dir string) (*dirmetapb.Metadata, error) {
	f, err := os.Open(filepath.Join(dir, Filename))
	switch {
	case os.IsNotExist(err):
		// Try the legacy file.
		return readOwners(dir)

	case err != nil:
		return nil, err
	}
	defer f.Close()

	// TODO(crbug.com/1104246): implement parsing of DIR_METADATA files.
	_ = f
	return nil, nil
}

// ReadMapping reads metadata from the given root directory and its
// subdirectories.
//
// The returned metadata is neither reduced, not expanded. It represents
// data from the files as is.
func ReadMapping(root string) (*Mapping, error) {
	ret := &Mapping{
		Dirs: map[string]*dirmetapb.Metadata{},
	}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if !info.IsDir() {
			return nil
		}

		// The key in ret.Dirs must be relative to the root.
		key, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		switch meta, err := ReadMetadata(path); {
		case err != nil:
			return errors.Annotate(err, "failed to read metadata of %q", path).Err()

		case meta != nil:
			ret.Dirs[key] = meta
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return ret, nil
}
