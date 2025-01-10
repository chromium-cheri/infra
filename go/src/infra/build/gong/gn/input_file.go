// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gn

import (
	"fmt"
	"os"
)

// InputFile represents a lazy-loadable file.
type InputFile struct {
	// The virtual name for representing this file. This does not take into
	// account whether the file was loaded from the secondary source tree (see
	// BuildSettings secondary_source_path).
	name SourceFile
	// The physical name tells the actual name on disk, if there is one.
	physicalName string
	// The friendly name can be set to override the name() in cases where there
	// is no name (like contents is directly set) or if the name doesn't
	// make sense. This will be displayed in error messages.
	friendlyName   string
	contentsLoaded bool
	contents       string
}

// Load loads the given file synchronously, returning true on success.
func (f *InputFile) Load(systemPath string) error {
	b, err := os.ReadFile(systemPath)
	if err != nil {
		return fmt.Errorf("failed to load path: %w", err)
	}
	f.contents = string(b)
	f.contentsLoaded = true
	return nil
}
