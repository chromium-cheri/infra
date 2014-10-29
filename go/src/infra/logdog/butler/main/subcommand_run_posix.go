// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build darwin dragonfly freebsd linux netbsd openbsd

package main

import (
	"path/filepath"

	"github.com/golang/glog"
)

// Returns the POSIX stream server environment variable value given the configured stream server path.
func (cmd *runCommandRun) getStreamServerEnv() (string, error) {
	value := cmd.StreamServerPath

	// Try to get the absolute path
	value, err := filepath.Abs(value)
	if err != nil {
		glog.Warningf("Failed to get absolute path of socket [%s]: %v", value, err)
	}

	return value, nil
}
