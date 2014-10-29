// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pathtools

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	// If a filename begins with this sequence, expand it.
	UserHomeExpansion = "~"
)

// Returns a user's home directory.
type UserHomeLookup interface {
	GetUserHome(string) (string, error)
}

// Expands a path, specifically substituting an opening UserHomeExpansion sequence with the appropriate
// home directory.
//
// If lookup is nil, the default lookup using the local OS will be used.
func Expand(path string, lookup UserHomeLookup) (string, error) {
	path = strings.TrimSpace(path)
	if !strings.HasPrefix(path, UserHomeExpansion) {
		return path, nil
	}

	// Resolve our lookup function.
	lookup = resolveLookup(lookup)

	// Strip off the specific tilde component.
	var suffix string
	idx := strings.IndexRune(path, os.PathSeparator)
	if idx != -1 {
		path, suffix = path[:idx], path[idx:]
	}

	var username string
	if path != UserHomeExpansion {
		// A specific user was specified (e.g., ~someguy)
		username = path[len(UserHomeExpansion):]
	}
	homedir, err := lookup.GetUserHome(username)
	if err != nil {
		return "", err
	}
	return filepath.Join(homedir, suffix), nil
}

// Returns a UserHomeLookup to use based on the supplied parameters. If nil is supplied,
// the default (OS) will be used.
func resolveLookup(value UserHomeLookup) UserHomeLookup {
	if value != nil {
		return value
	}
	return new(osUserHomeLookup)
}
