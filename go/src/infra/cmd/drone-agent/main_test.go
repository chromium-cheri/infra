// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestReadVersionFile(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input string
		want  string
	}{
		{input: "12345", want: "12345"},
		{input: "00000", want: "00000"},
		{input: "12", want: "12"},
		{input: "12212121", want: "12212121"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.input, func(t *testing.T) {
			tmpdir := os.TempDir()
			t.Cleanup(func() { os.RemoveAll(tmpdir) })
			testFile := filepath.Join(tmpdir, "version_file")
			if err := os.WriteFile(testFile, []byte(c.input), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := readVersionFile(testFile, "unknown")
			if err != nil {
				t.Fatalf("unexpected error from readVersionFile: %s", err)
			}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
	t.Run("No Path", func(t *testing.T) {
		got, err := readVersionFile("", "unknown")
		if err == nil {
			t.Error("Read Version file should error out.")
		}
		if got != "unknown" {
			t.Errorf("Got: %v; want unknown", got)
		}
	})
	t.Run("Wrong path", func(t *testing.T) {
		got, err := readVersionFile("does_not_exist/version_file", "unknown")
		if err == nil {
			t.Error("Read Version file should error out.")
		}
		if got != "unknown" {
			t.Errorf("Got: %v; want unknown", got)
		}
	})
	t.Run("Non numeric version", func(t *testing.T) {
		tmpdir := os.TempDir()
		t.Cleanup(func() { os.RemoveAll(tmpdir) })
		testFile := filepath.Join(tmpdir, "version_file")
		if err := os.WriteFile(testFile, []byte("aa123"), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := readVersionFile(testFile, "unknown")
		if err == nil {
			t.Error("Read Version file should error out.")
		}
		if got != "unknown" {
			t.Errorf("Got: %v; want unknown", got)
		}
	})
}
