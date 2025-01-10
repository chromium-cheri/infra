// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gn

import "path/filepath"

var intern symtab

// SourceFile represents a file within the source tree. Always begins in a slash, never
// ends in one.
type SourceFile struct {
	value string
}

func makeSourceFile(value string) SourceFile {
	return SourceFile{
		value: intern.Intern(value),
	}
}

// Dir returns the directory of the file.
// TODO: return SourceDir?
func (f *SourceFile) Dir() string {
	return filepath.Dir(f.value)
}
