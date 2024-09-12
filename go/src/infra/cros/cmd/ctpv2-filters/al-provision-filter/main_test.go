// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"log"
	"os"
	"testing"
)

func TestUpdateTestCases_GetLatestGreenBuildNumber(t *testing.T) {
	bn, err := GetLatestGreenBuildNumber(log.New(os.Stdout, "", 0))
	if err != nil {
		t.Errorf("No err expected. Found %v\n", err)
	}
	t.Logf("Found build number :%d", bn)
}
