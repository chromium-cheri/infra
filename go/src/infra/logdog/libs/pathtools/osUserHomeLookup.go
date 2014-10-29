// Copyright (c) 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// build: -coverage

package pathtools

import (
	"os/user"
)

type osUserHomeLookup struct{}

// Implements UserHomeLookup
func (*osUserHomeLookup) GetUserHome(username string) (string, error) {
	var u *user.User
	var err error
	if username == "" {
		u, err = user.Current()
	} else {
		u, err = user.Lookup(username)
	}
	if err != nil {
		return "", err
	}
	return u.HomeDir, nil
}
