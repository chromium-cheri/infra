// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package util

import (
	"strings"

	"infra/unifiedfleet/app/constants"
)

// GetPageSize gets the correct page size for List pagination
func GetPageSize(pageSize int32) int32 {
	switch {
	case pageSize == 0:
		return constants.DefaultPageSize
	case pageSize > constants.MaxPageSize:
		return constants.MaxPageSize
	default:
		return pageSize
	}
}

// FormatResourceName extracts string after a given string sequence
// used for extracting the ID from the resourcename
func FormatResourceName(name string, a string) string {
	// Get substring after a string.
	name = strings.TrimSpace(name)
	pos := strings.LastIndex(name, a)
	if pos == -1 {
		return name
	}
	adjustedPos := pos + len(a)
	if adjustedPos >= len(name) {
		return name
	}
	return name[adjustedPos:]
}
