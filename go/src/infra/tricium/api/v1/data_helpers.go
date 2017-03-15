// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tricium

import (
	"fmt"
	"reflect"
)

var dataTypeToPath = map[string]string{
	"*tricium.Data_GitFileDetails": "tricium/data/git_file_details.json",
	"*tricium.Data_Files":          "tricium/data/files.json",
	"*tricium.Data_ClangDetails":   "tricium/data/clang_details.json",
	"*tricium.Data_Results":        "tricium/data/results.json",
}

// GetPathForDataType returns the file path to use for the provided Tricium data type.
func GetPathForDataType(t reflect.Type) (string, error) {
	p, ok := dataTypeToPath[t.String()]
	if !ok {
		return "", fmt.Errorf("unknown path for data type, type: %s", t.String())
	}
	return p, nil
}
