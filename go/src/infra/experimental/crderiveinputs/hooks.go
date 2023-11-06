// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"go.chromium.org/luci/common/data/stringset"
)

type HookImpl interface {
	HandleHook(oracle *Oracle, cwd string, action *GclientHook) (handled bool, err error)
}

var Hooks = []HookImpl{
	DownloadFromGCS{},
}

var knownPythonNames = stringset.NewFromSlice(
	"python",
	"python2",
	"python3",
	"vpython",
	"vpython2",
	"vpython3",
)
