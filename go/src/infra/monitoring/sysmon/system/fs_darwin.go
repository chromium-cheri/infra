// Copyright (c) 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package system

var (
	fstypeBlacklist = map[string]struct{}{
		"devfs":  {},
		"nfs":    {},
		"vmhgfs": {},
		"autofs": {},
	}
)

func isBlacklistedFstype(fstype string) bool {
	_, ok := fstypeBlacklist[fstype]
	return ok
}

func removeDiskDevices(names []string) []string {
	return names
}
