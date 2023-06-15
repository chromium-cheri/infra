// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// To generate mocks use:
// mockgen -source=internal/execs/wifirouter/controller/router_host_access.go -destination internal/execs/wifirouter/controller/mocks/router_host_access.go -package mocks
// Then re-add the copyright to the top.

package controller

import (
	"context"
	"time"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/types/known/durationpb"
	"infra/cros/recovery/internal/components/cros"
	"infra/cros/recovery/logger"
	"infra/cros/recovery/tlw"
)

// RouterHostAccess is a wrapper around tlw.Access for wifi router hosts that
// abstracts out router-specific access variations (e.g. ssh username changes)
// and provides utilities for common router access needs.
type RouterHostAccess interface {
	// Run calls tlw.Access.Run with the provided request.
	//
	// The SshUsername and Resource fields of the tlw.RunRequest are populated
	// prior to calling tlw.Access.Run with the values saved for this router.
	Run(ctx context.Context, request *tlw.RunRequest) *tlw.RunResult

	// TestPath runs `test <testFlag> <remotePath>` on the router returns the
	// result of the test.
	//
	// If the run exit code is 0 (test pass), true is returned.
	// If the run exit code is 1 (test fail), false is returned.
	// If the run exit code is anything else, a non-nil error is returned.
	TestPath(ctx context.Context, testFlag, remotePath string) (bool, error)

	// FileExists checks the remote host for a file's existence at remoteFilePath.
	// Returns true if a regular file is found at the given path on the router, or
	// false if no file was found. A non-nil error is returned only if it is
	// unable to determine if the file exists or not.
	FileExists(ctx context.Context, remoteFilePath string) (bool, error)

	// CatFile runs `cat <remoteFilePath>` on the router host and returns the
	// stdout (the file contents) as a string.
	CatFile(ctx context.Context, remoteFilePath string) (string, error)

	// Reboot runs `reboot` on the router host and then waits for the reboot to
	// complete. The reboot is seen as finished when the device is ssh-able again.
	Reboot(ctx context.Context) error

	// WaitUntilSSHable blocks until the router host is ssh-able. Ssh access will
	// be reattempted until it is successful or until waitTime is reached. Each
	// additional attempt is delayed by the waitInterval.
	WaitUntilSSHable(ctx context.Context, waitTime, waitInterval time.Duration) error

	// TrySsh will attempt to run a simple bash command ("true") on the host over
	// ssh to validate that it can connect to the device and run a command.
	TrySsh(ctx context.Context) error
}

type routerHostAccess struct {
	log                 logger.Logger
	hostAccess          tlw.Access
	resource            string
	sshUsernameOverride string
}

func newRouterHostAccess(log logger.Logger, hostAccess tlw.Access, resource string, deviceType labapi.WifiRouterDeviceType) RouterHostAccess {
	h := &routerHostAccess{
		log:        log,
		hostAccess: hostAccess,
		resource:   resource,
	}
	if deviceType == labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_ASUSWRT {
		h.sshUsernameOverride = asusWrtSshUser
	}
	return h
}

// Run calls tlw.Access.Run with the provided request.
//
// The SshUsername and Resource fields of the tlw.RunRequest are populated
// prior to calling tlw.Access.Run with the values saved for this router.
func (h *routerHostAccess) Run(ctx context.Context, request *tlw.RunRequest) *tlw.RunResult {
	if h.sshUsernameOverride != "" {
		request.SshUsername = h.sshUsernameOverride
	}
	request.Resource = h.resource
	return h.hostAccess.Run(ctx, request)
}

// runner implements components.Runner.
func (h *routerHostAccess) runner(ctx context.Context, timeout time.Duration, cmd string, args ...string) (string, error) {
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

// TestPath runs `test <testFlag> <remotePath>` on the router returns the
// result of the test.
//
// If the run exit code is 0 (test pass), true is returned.
// If the run exit code is 1 (test fail), false is returned.
// If the run exit code is anything else, a non-nil error is returned.
func (h *routerHostAccess) TestPath(ctx context.Context, testFlag, remotePath string) (bool, error) {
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
	return false, errors.Reason("failed to run 'test %s %q' on host: got unexpected exit code: %s", testFlag, remotePath, runResult.String()).Err()
}

// FileExists checks the remote host for a file's existence at remoteFilePath.
// Returns true if a regular file is found at the given path on the router, or
// false if no file was found. A non-nil error is returned only if it is
// unable to determine if the file exists or not.
func (h *routerHostAccess) FileExists(ctx context.Context, remoteFilePath string) (bool, error) {
	return h.TestPath(ctx, "-f", remoteFilePath)
}

// CatFile runs `cat <remoteFilePath>` on the router host and returns the
// stdout (the file contents) as a string.
func (h *routerHostAccess) CatFile(ctx context.Context, remoteFilePath string) (string, error) {
	runResult := h.Run(ctx, &tlw.RunRequest{
		Command: "cat",
		Args:    []string{remoteFilePath},
	})
	if runResult.ExitCode == 0 {
		return runResult.Stdout, nil
	}
	return "", errors.Reason("failed to cat host file %q: got unexpected exit code: %s", remoteFilePath, runResult.String()).Err()
}

// Reboot runs `reboot` on the router host and then waits for the reboot to
// complete. The reboot is seen as finished when the device is ssh-able again.
func (h *routerHostAccess) Reboot(ctx context.Context) error {
	// Start reboot over ssh.
	h.log.Debugf("Rebooting router host over ssh")
	h.Run(ctx, &tlw.RunRequest{
		Command:      "reboot",
		InBackground: true,
	})

	// Wait to give it time to shut down ssh until verifying it is back up.
	h.log.Debugf("Waiting 10s for router host to start rebooting before reconnecting")
	time.Sleep(10 * time.Second)
	h.log.Debugf("Attempting to reconnect to router host after reboot")
	return h.WaitUntilSSHable(ctx, 3*time.Minute, 10*time.Second)
}

// WaitUntilSSHable blocks until the router host is ssh-able. Ssh access will
// be reattempted until it is successful or until waitTime is reached. Each
// additional attempt is delayed by the waitInterval.
func (h *routerHostAccess) WaitUntilSSHable(ctx context.Context, waitTime, waitInterval time.Duration) error {
	return cros.WaitUntilSSHable(ctx, waitTime, waitInterval, h.runner, h.log)
}

// TrySsh will attempt to run a simple bash command ("true") on the host over
// ssh to validate that it can connect to the device and run a command.
func (h *routerHostAccess) TrySsh(ctx context.Context) error {
	runResult := h.Run(ctx, &tlw.RunRequest{
		Command: "true",
	})
	if runResult.ExitCode != 0 {
		return errors.Reason("got non-zero exit code trying to run \"true\" on host over ssh: %s", runResult.String()).Err()
	}
	return nil
}
