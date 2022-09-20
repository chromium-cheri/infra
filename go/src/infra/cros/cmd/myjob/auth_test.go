// Copyright 2022 The ChromiumOS Authors.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"fmt"
	"os/exec"
	"testing"

	"infra/cros/internal/cmd"
)

// fakeBBAuthInfoRunner creates a FakeCommandRunner for `bb auth-info`.
func fakeBBAuthInfoRunner(exitCode int) cmd.FakeCommandRunner {
	return cmd.FakeCommandRunner{
		ExpectedCmd: []string{"bb", "auth-info"},
		FailCommand: exitCode != 0,
		FailError:   createCmdFailError(exitCode),
	}
}

// createCmdFailError creates an error with the desired exit status.
func createCmdFailError(exitCode int) error {
	return exec.Command("bash", "-c", fmt.Sprintf("exit %d", exitCode)).Run()
}

// TestIsLUCIToolAuthed tests myjobRunBase.IsLUCIToolAuthed() by mocking `bb auth-info` output.
func TestIsLUCIToolAuthed(t *testing.T) {
	var m myjobRunBase
	ctx := context.Background()
	for i, testCase := range []struct {
		bbExitCode   int
		expectAuthed bool
		expectErr    bool
	}{
		{0, true, false},
		{1, false, false},
		{2, false, true},
	} {
		m.cmdRunner = fakeBBAuthInfoRunner(testCase.bbExitCode)
		authed, err := m.IsLUCIToolAuthed(ctx, "bb")
		if authed != testCase.expectAuthed {
			t.Errorf("#%d: IsLUCIToolAuthed returned %v; want %v", i, authed, testCase.expectAuthed)
		}
		if testCase.expectErr && err == nil {
			t.Errorf("#%d: IsLUCIToolAuthed returned no error; want error", i)
		}
		if !testCase.expectErr && err != nil {
			t.Errorf("#%d: IsLUCIToolAuthed returned an error; want no error. Returned error: %+v", i, err)
		}
	}
}

// TestEnsureLUCIToolAuthed tests myjobRunBase.EnsureLUCIToolAuthed() by mocking `bb auth-info` output.
func TestEnsureLUCIToolAuthed(t *testing.T) {
	var m myjobRunBase
	ctx := context.Background()
	for i, testCase := range []struct {
		bbExitCode  int
		expectError bool
	}{
		{0, false}, // User is logged in
		{1, true},  // User is logged out
		{2, true},  // Unexpected error
	} {
		m.cmdRunner = fakeBBAuthInfoRunner(testCase.bbExitCode)
		err := m.EnsureLUCIToolAuthed(ctx, "bb")
		if err == nil && testCase.expectError {
			t.Errorf("#%d: EnsureLUCIToolAuthed returned no error; want error", i)
		} else if err != nil && !testCase.expectError {
			t.Errorf("#%d: EnsureLUCIToolAuthed returned an error; want no error. Returned error: %+v", i, err)
		}
	}
}
