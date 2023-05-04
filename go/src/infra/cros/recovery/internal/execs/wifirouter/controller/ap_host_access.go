// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"regexp"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/tlw"
)

type apHostAccess struct {
	HostAccess          tlw.Access
	SshUsernameOverride string
}

func newApHostAccess(hostAccess tlw.Access, sshUsernameOverride string) *apHostAccess {
	return &apHostAccess{
		HostAccess:          hostAccess,
		SshUsernameOverride: sshUsernameOverride,
	}
}

func (h *apHostAccess) Run(ctx context.Context, request *tlw.RunRequest) *tlw.RunResult {
	if h.SshUsernameOverride != "" {
		request.SshUsername = h.SshUsernameOverride
	}
	return h.HostAccess.Run(ctx, request)
}

func (h *apHostAccess) TestPath(ctx context.Context, testFlag, remotePath string) (bool, error) {
	runResult := h.Run(ctx, &tlw.RunRequest{
		Command: "test",
		Args:    []string{testFlag, remotePath},
	})
	if runResult.ExitCode == 0 {
		return true, nil
	}
	if runResult.ExitCode == 1 {
		return false, nil
	}
	return false, errors.Reason("failed to run 'test %s %q' on host: got unexpected exit code %d", testFlag, remotePath, runResult.ExitCode).Err()
}

// FileExists checks the host for the file at remoteFilePath and returns
// true if remoteFilePath exists and is a regular file.
func (h *apHostAccess) FileExists(ctx context.Context, remoteFilePath string) (bool, error) {
	return h.TestPath(ctx, "-f", remoteFilePath)
}

// CatFile returns the contents of a file on the remote host, as printed by
// the "cat" command.
func (h *apHostAccess) CatFile(ctx context.Context, remoteFilePath string) (string, error) {
	runResult := h.Run(ctx, &tlw.RunRequest{
		Command: "cat",
		Args:    []string{remoteFilePath},
	})
	if runResult.ExitCode == 0 {
		return runResult.Stdout, nil
	}
	return "", errors.Reason("failed to cat host file %q: got unexpected exit code %d", remoteFilePath, runResult.ExitCode).Err()
}

// FileContentsMatch checks if the file at remoteFilePath on the remote
// host exists and that its contents match using the regex string matchRegex.
//
// Returns true if the file exists and its contents matches. Returns false
// with a nil error if the file does not exist.
func (h *apHostAccess) FileContentsMatch(ctx context.Context, remoteFilePath, matchRegex string) (bool, error) {
	// Verify that the file exists.
	fileExists, err := h.FileExists(ctx, remoteFilePath)
	if err != nil {
		return false, errors.Annotate(err, "failed to check for the existence of file %q", remoteFilePath).Err()
	}
	if !fileExists {
		return false, nil
	}

	// Verify that the file contents match.
	matcher, err := regexp.Compile(matchRegex)
	if err != nil {
		return false, errors.Annotate(err, "failed to compile regex string %q", matchRegex).Err()
	}
	fileContents, err := h.CatFile(ctx, remoteFilePath)
	if err != nil {
		return false, err
	}
	return matcher.MatchString(fileContents), nil
}
