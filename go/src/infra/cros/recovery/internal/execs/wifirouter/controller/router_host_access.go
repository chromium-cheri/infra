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

type RouterHostAccess interface {
	Run(ctx context.Context, request *tlw.RunRequest) *tlw.RunResult
	TestPath(ctx context.Context, testFlag, remotePath string) (bool, error)
	FileExists(ctx context.Context, remoteFilePath string) (bool, error)
	CatFile(ctx context.Context, remoteFilePath string) (string, error)
	Reboot(ctx context.Context) error
	WaitUntilSSHable(ctx context.Context, waitTime, waitInterval time.Duration) error
	TrySsh(ctx context.Context) error
}

type apHostAccess struct {
	log                 logger.Logger
	hostAccess          tlw.Access
	resource            string
	sshUsernameOverride string
}

func newRouterHostAccess(log logger.Logger, hostAccess tlw.Access, resource string, deviceType labapi.WifiRouterDeviceType) RouterHostAccess {
	h := &apHostAccess{
		log:        log,
		hostAccess: hostAccess,
		resource:   resource,
	}
	if deviceType == labapi.WifiRouterDeviceType_WIFI_ROUTER_DEVICE_TYPE_ASUSWRT {
		h.sshUsernameOverride = asusWrtSshUser
	}
	return h
}

func (h *apHostAccess) Run(ctx context.Context, request *tlw.RunRequest) *tlw.RunResult {
	if h.sshUsernameOverride != "" {
		request.SshUsername = h.sshUsernameOverride
	}
	request.Resource = h.resource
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
	return false, errors.Reason("failed to run 'test %s %q' on host: got unexpected exit code: %s", testFlag, remotePath, runResult.String()).Err()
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
	return "", errors.Reason("failed to cat host file %q: got unexpected exit code: %s", remoteFilePath, runResult.String()).Err()
}

// Reboot will reboot the device over ssh and wait for it to come back up.
func (h *apHostAccess) Reboot(ctx context.Context) error {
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

// WaitUntilSSHable calls cros.WaitUntilSSHable for this host which waits until
// the host is ssh-able again.
func (h *apHostAccess) WaitUntilSSHable(ctx context.Context, waitTime, waitInterval time.Duration) error {
	return cros.WaitUntilSSHable(ctx, waitTime, waitInterval, h.runner, h.log)
}

// TrySsh will attempt to run a simple bash command ("true") on the host over
// ssh to validate that it can connect to the device and run a command.
func (h *apHostAccess) TrySsh(ctx context.Context) error {
	runResult := h.Run(ctx, &tlw.RunRequest{
		Command: "true",
	})
	if runResult.ExitCode != 0 {
		return errors.Reason("got non-zero exit code trying to run \"true\" on host over ssh: %s", runResult.String()).Err()
	}
	return nil
}
