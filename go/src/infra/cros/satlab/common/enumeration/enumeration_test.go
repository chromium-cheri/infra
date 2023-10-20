// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package enumeration

import (
	"errors"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestGetPathContent(t *testing.T) {
	f, err := os.CreateTemp("", "idVendor")
	if err != nil {
		t.Errorf("Failed to create file for testing")
	}
	defer os.Remove(f.Name())

	if _, err := f.WriteString("18d1"); err != nil {
		t.Errorf("Failed to create file for testing")
	}

	cases := []struct {
		input  string
		output string
		err    error
	}{
		{
			f.Name(),
			"18d1",
			nil,
		},
	}

	for _, tt := range cases {
		expected := tt.output
		actual, err := getPathContent(tt.input)

		if diff := cmp.Diff(expected, actual); diff != "" {
			t.Errorf("Expected: %v, unexpected diff: %s", expected, diff)
		}

		if !errors.Is(err, tt.err) {
			t.Errorf("Expected: %v, got: %v", tt.err, err)
		}
	}

}
