// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"os"
	"regexp"

	"go.chromium.org/luci/common/errors"
)

var MajorVersionRegex = regexp.MustCompile(`(\d+)\..*`)

func isMacOSVersionOrLater(ctx context.Context, requiredMajorVersion string) (bool, error) {
	curVersion, err := getCurVersion(ctx)
	if err != nil {
		return false, errors.Fmt("failed to get current os version: %w", err)
	}

	result := MajorVersionRegex.FindStringSubmatch(curVersion)
	if len(result) == 0 {
		return false, errors.Fmt("unable to parse MacOS Version from %s", curVersion)
	}

	curMajorVersion := result[1]

	return curMajorVersion >= requiredMajorVersion, nil
}

func isMacOS13OrLater(ctx context.Context) (bool, error) {
	return isMacOSVersionOrLater(ctx, "13")
}

func isMacOS14OrLater(ctx context.Context) (bool, error) {
	return isMacOSVersionOrLater(ctx, "14")
}

func getCurVersion(ctx context.Context) (string, error) {
	out, err := RunOutput(ctx, "sw_vers", "-productVersion")
	if err != nil {
		return "", errors.Fmt("failed to run sw_vers -productVersion: %w", err)
	}
	return out, nil
}

func renameDirectory(originDirectoryName string, destinationDirectoryName string) error {
	// Check if the origin directory exists
	if _, err := os.Stat(originDirectoryName); os.IsNotExist(err) {
		return errors.Fmt("Error: origin directory %s does not exist: %w", originDirectoryName, err)
	}

	// Check if the destination directory exists
	if _, err := os.Stat(destinationDirectoryName); err == nil {
		// Destination directory exists, remove it
		err = os.RemoveAll(destinationDirectoryName)
		if err != nil {
			return errors.Fmt("Error removing existing directory: %s: %w", destinationDirectoryName, err)
		}
	}

	// Rename the directory
	err := os.Rename(originDirectoryName, destinationDirectoryName)
	if err != nil {
		return errors.Fmt("Error renaming directory.: %w", err)
	}

	return nil
}
