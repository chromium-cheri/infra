// Copyright 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testrm

import (
	"os"
	"path/filepath"
	"time"

	"github.com/luci/luci-go/common/logging"
	"golang.org/x/net/context"
)

func statsRecursive(ctx context.Context, filePath string) (t time.Time, isDir bool, size int64, err error) {
	fi, err := os.Lstat(filePath)
	if err != nil {
		return
	}
	t = fi.ModTime()
	isDir = fi.IsDir()
	size = fi.Size()
	if !isDir {
		return
	}

	var stack = []string{filePath}
	for len(stack) > 0 {
		filePath = stack[len(stack)-1]
		stack = stack[0 : len(stack)-1]

		var elems []string

		func() {
			f, err := os.Open(filePath)
			defer func() {
				if err := f.Close(); err != nil {
					logging.Errorf(ctx, "Error closing file: %s", err)
				}
			}()
			if err != nil {
				return
			}

			elems, err = f.Readdirnames(0)
			if err != nil {
				return
			}
		}()

		for _, elem := range elems {
			elemPath := filepath.Join(filePath, elem)
			fi, err = os.Lstat(elemPath)
			if err != nil {
				continue
			}
			if t.Before(fi.ModTime()) {
				t = fi.ModTime()
			}
			size += fi.Size()
			if fi.IsDir() {
				stack = append(stack, elemPath)
			}
		}
	}
	return
}

func rmrec(ctx context.Context, path string) error {
	t, isDir, size, err := statsRecursive(ctx, path)
	logging.Debugf(ctx, "Deleting %s: last touched %s, isDir=%s, size=%d, err: %s",
		path, t, isDir, size, err)
	return os.RemoveAll(path)
}
