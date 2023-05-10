// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"regexp"
	"time"

	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/types/known/durationpb"
	"infra/cros/recovery/internal/components/cros"
	"infra/cros/recovery/logger"
	"infra/cros/recovery/tlw"
)

type ApHostAccess interface {
	Run(ctx context.Context, request *tlw.RunRequest) *tlw.RunResult
	TestPath(ctx context.Context, testFlag, remotePath string) (bool, error)
	FileExists(ctx context.Context, remoteFilePath string) (bool, error)
	CatFile(ctx context.Context, remoteFilePath string) (string, error)
	FileContentsMatch(ctx context.Context, remoteFilePath, matchRegex string) (bool, error)
	Reboot(ctx context.Context) error
	WaitUntilSSHable(ctx context.Context, waitTime, waitInterval time.Duration) error
}

type apHostAccess struct {
	log                 logger.Logger
	hostAccess          tlw.Access
	sshUsernameOverride string
}

func newApHostAccess(log logger.Logger, hostAccess tlw.Access, sshUsernameOverride string) ApHostAccess {
	return &apHostAccess{
		log:                 log,
		hostAccess:          hostAccess,
		sshUsernameOverride: sshUsernameOverride,
	}
}

func (h *apHostAccess) Run(ctx context.Context, request *tlw.RunRequest) *tlw.RunResult {
	if h.sshUsernameOverride != "" {
		request.SshUsername = h.sshUsernameOverride
	}
	return h.hostAccess.Run(ctx, request)
}

// runner implements components.Runner.
func (h *apHostAccess) runner(ctx context.Context, timeout time.Duration, cmd string, args ...string) (string, error) {
	runResult := h.Run(ctx, &tlw.RunRequest{
		Command: cmd,
		Args:    args,
		Timeout: durationpb.New(timeout),
	})
	if runResult.ExitCode != 0 {
		return "", errors.Reason("run of command %q result returned non-zero exit code: %s", cmd, runResult.String()).Err()
	}
	return runResult.Stdout, nil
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

// Reboot will reboot the device over ssh and wait for it to come back up.
func (h *apHostAccess) Reboot(ctx context.Context) error {
	// Start reboot over ssh.
	h.Run(ctx, &tlw.RunRequest{
		Command:      "reboot",
		InBackground: true,
	})

	// Wait to give it time to shut down ssh until verifying it is back up.
	time.Sleep(10 * time.Second)
	return h.WaitUntilSSHable(ctx, 3*time.Minute, 10*time.Second)
}

// WaitUntilSSHable calls cros.WaitUntilSSHable for this host which waits until
// the host is ssh-able again.
func (h *apHostAccess) WaitUntilSSHable(ctx context.Context, waitTime, waitInterval time.Duration) error {
	return cros.WaitUntilSSHable(ctx, waitTime, waitInterval, h.runner, h.log)
}
