// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package utils

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func prepareTestData(t *testing.T, name string) string {
	// Create a file
	fp, err := os.Create(name)
	if err != nil {
		t.Fatalf("Can't create a file")
	}

	// Write some data to the file
	_, err = fp.WriteString(`zeo`)
	if err != nil {
		t.Fatalf("Can't close file")
	}

	// Close the file
	err = fp.Close()
	if err != nil {
		t.Fatalf("Can't close file")
	}

	// Get the path
	path, err := filepath.Abs(name)
	if err != nil {
		t.Fatalf("Can't get the path")
	}
	return path
}

func TestExecuteSingleCommandShouldSuccess(t *testing.T) {
	path := prepareTestData(t, "execute_single_command.test")
	defer func(name string) {
		err := os.Remove(name)
		if err != nil {
			t.Fatalf("Can't delete a file")
		}
	}(path)

	var result bytes.Buffer
	err := ExecuteMultipleCommand(
		&result,
		exec.Command("cat", path),
	)

	if err != nil {
		t.Errorf("execute `cat` command should success, got an {%v}", err)
		return
	}

	res := string(result.Bytes())
	if diff := cmp.Diff(res, "zeo"); diff != "" {
		t.Errorf("Expect zeo, got {%v}", res)
	}
}

func TestExecuteMultipleCommandShouldSuccess(t *testing.T) {
	path := prepareTestData(t, "execute_multiple_command.test")
	defer func(name string) {
		err := os.Remove(name)
		if err != nil {
			t.Fatalf("Can't delete a file")
		}
	}(path)

	var result bytes.Buffer
	err := ExecuteMultipleCommand(
		&result,
		exec.Command("cat", path),
		exec.Command("grep", "z"),
	)

	if err != nil {
		t.Errorf("execute `cat` command should success, got an {%v}", err)
		return
	}

	res := string(result.Bytes())
	if diff := cmp.Diff(res, "zeo\n"); diff != "" {
		t.Errorf("Expect zeo, got {%v}", res)
	}
}
