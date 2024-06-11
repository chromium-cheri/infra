// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/common/logging"
)

const (
	crosTestDirPrefix = "cros-test-"
)

// crosTestDir returns the path to cros-test-% dir in the given dirPath.
// It returns empty if no dir was found.
func crosTestDir(ctx context.Context, dirPath string) string {
	crosTestDir, err := findDirWithPrefix(dirPath, crosTestDirPrefix)
	if err != nil {
		logging.Warningf(ctx, "Unable to find crosTestDir with prefix: %s in dir: %s. Error: %v", crosTestDirPrefix, dirPath, err)
		return ""
	}

	return crosTestDir
}

// findDirWithPrefix walks the dirPath until it finds a dir with prefix.
func findDirWithPrefix(dirPath, prefix string) (string, error) {
	var foundDir string
	err := filepath.WalkDir(dirPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && strings.HasPrefix(d.Name(), prefix) {
			foundDir = path
			return filepath.SkipDir
		}
		return nil
	})

	if err != nil {
		return "", err
	}
	if foundDir == "" {
		return "", fmt.Errorf("no directory with prefix '%s' found", prefix)
	}
	return foundDir, nil
}
