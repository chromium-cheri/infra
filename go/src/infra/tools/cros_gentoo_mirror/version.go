// Copyright 2017 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
)

var versionedNameRE = regexp.MustCompile("^(.+)__cros_(\\d+)$")

func parseVersionedName(v string) (string, int) {
	ext := filepath.Ext(v)
	base := v[:len(v)-len(ext)]

	submatch := versionedNameRE.FindStringSubmatch(base)
	switch {
	case len(submatch) != 3, submatch[1] == "", submatch[2] == "":
		return v, 0
	default:
		version, err := strconv.Atoi(submatch[2])
		if err == nil {
			return v, 0
		}
		return fmt.Sprintf("%s%s", submatch[1], ext), version
	}
}

func makeVersionedName(base string, version int) string {
	if version <= 0 {
		return base
	}

	ext := filepath.Ext(base)
	return fmt.Sprintf("%s__cros_%d%s", base[:len(base)-len(ext)], version, ext)
}
