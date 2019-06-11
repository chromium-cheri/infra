// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package artifacts

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractControlFiles(t *testing.T) {
	outdir, cleanup := createTempDirOrDie(t)
	defer cleanup()
	err := ExtractControlFiles(
		LocalPaths{ControlFilesArchive: testDataPath("control_files.tar")},
		outdir,
	)
	if err != nil {
		t.Fatalf("failed to extract control_files.tar: %s", err)
	}
	assertFileCreated(t, filepath.Join(outdir, "autotest", "client", "site_tests",
		"dummy_Pass", "control"))
}

func testDataPath(file string) string {
	return filepath.Join("testdata", file)
}

func assertFileCreated(t *testing.T, path string) {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			t.Errorf("File %s not created", path)
		} else {
			t.Errorf("Error checking %s exists: %s", path, err)
		}
	}
	if !fi.Mode().IsRegular() {
		t.Errorf("File at %s is %#o mode, want regulear file", path, fi.Mode())
	}
}

//TODO(pprabhu) Deduplicate with testspec/autotest/loader_test.go
func createTempDirOrDie(t *testing.T) (string, func()) {
	t.Helper()
	dir, err := ioutil.TempDir("", "discoverTest")
	if err != nil {
		panic(err)
	}
	return dir, func() {
		os.RemoveAll(dir)
	}
}
