// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package fsutils

import (
	"io/fs"
)

// Override the default FileMode. This can be used for embedded files since
// golang's embed strips all the mode bits from files.
type FSWithMode struct {
	fs.FS
	ModeOverride func(info fs.FileInfo) (fs.FileMode, error)
}

type fileInfoWithMode struct {
	fs.FileInfo
	mode fs.FileMode
}

func (fi *fileInfoWithMode) Mode() fs.FileMode {
	return fi.mode
}

func (ef *FSWithMode) Stat(name string) (fs.FileInfo, error) {
	f, err := ef.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	mode, err := ef.ModeOverride(info)
	if err != nil {
		return nil, err
	}
	return &fileInfoWithMode{info, mode}, nil
}
