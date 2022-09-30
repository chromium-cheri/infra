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
		{input: "01234", want: "01234"},
		{input: "123", want: "unknown"},
		{input: "1234", want: "unknown"},
		{input: "123456", want: "unknown"},
		{input: "00000", want: "00000"},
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
			got, err := readVersionFile(testFile)
			if err != nil {
				t.Fatalf("unexpected error from readVersionFile: %s", err)
			}
			if diff := cmp.Diff(c.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}

}
