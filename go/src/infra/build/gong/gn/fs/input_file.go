// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package fs provides representation of GN input files.
package fs

import (
	"fmt"
	"os"
)

// InputFile represents a lazy-loadable file.
type InputFile struct {
	// Name is the virtual name for representing this file. This does not take into
	// account whether the file was loaded from the secondary source tree (see
	// BuildSettings secondarySourcePath).
	Name SourceFile

	contentsLoaded bool
	contents       string
}

// NewInputFile creates an input file from provided path.
func NewInputFile(name string) (*InputFile, error) {
	source, err := makeSourceFile(name)
	if err != nil {
		return nil, err
	}
	return &InputFile{Name: source}, nil
}

// Load loads the given file synchronously.
func (f *InputFile) Load(systemPath string) error {
	b, err := os.ReadFile(systemPath)
	if err != nil {
		return fmt.Errorf("failed to load path: %w", err)
	}
	f.contents = string(b)
	f.contentsLoaded = true
	return nil
}

// Contents represents contents of the file.
func (f InputFile) Contents() string {
	return f.contents
}

// SetContents sets contents for testing and in cases where this input doesn't
// actually refer to "a file".
func (f *InputFile) SetContents(contents string) {
	f.contents = contents
	f.contentsLoaded = true
}
