// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build windows

package cli

import (
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"

	"go.chromium.org/luci/common/errors"
)

// canonicalFSPath handles Windows-specific subst-ed drives.
// For example, if drive D: is mapped to C:\chromium\src and path is D:\foo, then
// C:\chromium\src\foo is returned.
func canonicalFSPath(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	// Given that a subst-ed drive can be mapped to another subst-ed drive,
	// canonicalize in a loop until reaching a non-subst-ed drive.
	for {
		volume := filepath.VolumeName(path)
		targetPath, err := getSubstTarget(volume)
		switch {
		case err != nil:
			return "", err
		case targetPath == "":
			// The path is canonical.
			return path, nil
		}

		// Remap our path to the target path.
		volumePath := volume
		if !strings.HasSuffix(volumePath, "\\") {
			volumePath += "\\"
		}
		relPath, err := filepath.Rel(volumePath, path)
		if err != nil {
			return "", err
		}
		path = filepath.Join(targetPath, relPath)
	}
}

// getSubstTarget returns the target path of the volume that was mapped using
// subst command.
// See https://docs.microsoft.com/en-us/windows-server/administration/windows-commands/subst
// If the volume isn't mapped using subst, then returns ("", nil).
func getSubstTarget(volume string) (string, error) {
	buf := make([]uint16, 1024)
	switch n, err := windows.QueryDosDevice(windows.StringToUTF16Ptr(volume), &buf[0], uint32(len(buf))); {
	case err != nil:
		return "", errors.Annotate(err, "failed to retrieve the target path of volume %q", volume).Err()
	case n == 0:
		// The volume is not mapped to anything.
		return "", nil
	}

	targetPath := windows.UTF16PtrToString(&buf[0])
	const prefix = "\\??\\"
	if !strings.HasPrefix(targetPath, prefix) {
		// Does not look like a subst-ed volume.
		return "", nil
	}
	return targetPath[len(prefix):], nil
}
