// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package functions includes helper functions for Tricium functions
// in subdirectories.
package functions

import (
	"fmt"
	"log"
	"path/filepath"

	"infra/tricium/api/v1"
)

// FilterFiles returns files whose basename matches any of the given patterns.
func FilterFiles(files []*tricium.Data_File, filters ...string) ([]*tricium.Data_File, error) {
	var filtered []*tricium.Data_File
	for _, f := range files {
		for _, filter := range filters {
			matched, err := filepath.Match(filter, filepath.Base(f.Path))
			if err != nil {
				return nil, fmt.Errorf("bad path_filters pattern %q: %v", filter, err)
			}
			if matched {
				filtered = append(filtered, f)
				break
			}
		}
	}
	return filtered, nil
}

// ExcludeBinary returns the files that are not binary files.
func ExcludeBinary(files []*tricium.Data_File) []*tricium.Data_File {
	var filtered []*tricium.Data_File
	for _, f := range files {
		if f.IsBinary {
			log.Printf("Filtering out binary file: %s", f.Path)
		} else {
			filtered = append(filtered, f)
		}
	}
	return filtered
}
