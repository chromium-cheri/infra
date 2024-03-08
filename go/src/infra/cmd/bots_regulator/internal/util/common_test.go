// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package util

import (
	usfpb "infra/unifiedfleet/api/v1/models"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCutHostnames(t *testing.T) {
	t.Parallel()

	lse := &usfpb.MachineLSE{
		Name: "machineLSEs/dut-1",
	}
	want := []string{
		"dut-1",
	}
	got, err := CutHostnames([]*usfpb.MachineLSE{lse})
	if err != nil {
		t.Fatalf("err should not be nil: %v\n", err)
	}
	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}
