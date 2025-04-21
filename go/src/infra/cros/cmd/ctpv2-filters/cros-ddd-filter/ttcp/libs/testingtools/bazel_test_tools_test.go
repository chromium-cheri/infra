// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testingtools

import (
	"testing"
)

func TestPrintFileTestDir(t *testing.T) {
	PrintFilesTestDirectory(t)
}
func TestPrintFileWorkspaceDir(t *testing.T) {
	PrintFilesWorkspaceDirectory(t)
}

func TestMissingResource(t *testing.T) {
	ExpectToFail(
		func(t testing.TB) {
			t.Log("Geting resource")
			GetResourceInTestDir(t, "notPresentFile")
			t.Log("Normal end of test")
		},
		t)
}
