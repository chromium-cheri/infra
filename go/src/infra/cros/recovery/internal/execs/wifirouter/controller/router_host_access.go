// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// To generate mocks use:
// mockgen -source=internal/execs/wifirouter/controller/router_host_access.go -destination internal/execs/wifirouter/controller/mocks/router_host_access.go -package mocks
// Then re-add the copyright to the top.

package controller

import (
	"context"
	"fmt"
	"strings"
	"time"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/protobuf/types/known/durationpb"
	"infra/cros/recovery/internal/components/cros"
	"infra/cros/recovery/internal/retry"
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

	// WgetURL will run "wget <downloadURL> [additionalWgetArgs...]" on the router
	// host. If the wget command fails, it will retry in 1 second intervals until
	// the maxAttempts or timeout has been reached.
	WgetURL(ctx context.Context, maxAttempts int, timeout time.Duration, downloadURL string, additionalWgetArgs ...string) (*tlw.RunResult, error)

	// ReadFileFromCacheServer downloads a file from the cache server through
	// the router host and then returns its contents as a string. No temporary file
	// is used on the router host, as its contents are taken from the stdout of wget.
	//
	// The cache server will download the file from GCS if it is not already cached.
	ReadFileFromCacheServer(ctx context.Context, maxDownloadAttempts int, downloadTimeout time.Duration, srcFilePath string) (string, error)

	// DownloadFileFromCacheServer downloads a file from the cache server to the
	// router host.
	//
	// The cache server will download the file from GCS if it is not already cached.
	DownloadFileFromCacheServer(ctx context.Context, maxDownloadAttempts int, downloadTimeout time.Duration, srcFilePath, dstFilePath string) error

	// PrepareCleanDir will delete (if it exists) and then recreate the directory
	// at remoteDirPath on the remote host.
	PrepareCleanDir(ctx context.Context, remoteDirPath string) error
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

// WgetURL will run "wget <downloadURL> [additionalWgetArgs...]" on the router
// host. If the wget command fails, it will retry in 1 second intervals until
// the maxAttempts or timeout has been reached.
func (h *routerHostAccess) WgetURL(ctx context.Context, maxAttempts int, timeout time.Duration, downloadURL string, additionalWgetArgs ...string) (*tlw.RunResult, error) {
	wgetRequest := &tlw.RunRequest{
		Command: "wget",
		Args: append([]string{
			downloadURL,
		}, additionalWgetArgs...),
	}
	var wgetResult *tlw.RunResult
	currentAttempt := 1
	if err := retry.WithTimeout(ctx, time.Second, timeout, func() error {
		if currentAttempt > maxAttempts {
			return errors.Reason("max attempts (%d) reached", maxAttempts).Err()
		}
		wgetResult = h.Run(ctx, wgetRequest)
		if wgetResult.ExitCode != 0 {
			return errors.Reason("non-zero wget exit code %d", wgetResult.ExitCode).Err()
		}
		currentAttempt += 1
		return nil
	}, fmt.Sprintf("router host wget %s", strings.Join(wgetRequest.Args, " "))); err != nil {
		return nil, errors.Annotate(err, "failed to download file from %q on router host: %s", downloadURL, wgetResult.String()).Err()
	}
	return wgetResult, nil
}

// ReadFileFromCacheServer downloads a file from the cache server through
// the router host and then returns its contents as a string. No temporary file
// is used on the router host, as its contents are taken from the stdout of wget.
//
// The cache server will download the file from GCS if it is not already cached.
func (h *routerHostAccess) ReadFileFromCacheServer(ctx context.Context, maxDownloadAttempts int, downloadTimeout time.Duration, srcFilePath string) (string, error) {
	// Prepare file for download from cache server.
	downloadURL, err := h.hostAccess.GetCacheUrl(ctx, h.resource, srcFilePath)
	if err != nil {
		return "", errors.Annotate(err, "failed to get download URL from cache server for file path %q", srcFilePath).Err()
	}
	// Download file from cache server to router with wget to stdout.
	wgetResult, err := h.WgetURL(ctx, maxDownloadAttempts, downloadTimeout, downloadURL, "-q", "-O", "-")
	if err != nil {
		return "", err
	}
	return wgetResult.Stdout, nil
}

// DownloadFileFromCacheServer downloads a file from the cache server to the
// router host.
//
// The cache server will download the file from GCS if it is not already cached.
func (h *routerHostAccess) DownloadFileFromCacheServer(ctx context.Context, maxDownloadAttempts int, downloadTimeout time.Duration, srcFilePath, dstFilePath string) error {
	// Prepare file for download from cache server.
	downloadURL, err := h.hostAccess.GetCacheUrl(ctx, h.resource, srcFilePath)
	if err != nil {
		return errors.Annotate(err, "failed to get download URL from cache server for file path %q", srcFilePath).Err()
	}
	// Download file from cache server to router with wget to dstFilePath.
	if _, err := h.WgetURL(ctx, maxDownloadAttempts, downloadTimeout, downloadURL, "-O", dstFilePath); err != nil {
		return err
	}
	return nil
}

// PrepareCleanDir will delete (if it exists) and then recreate the directory
// at remoteDirPath on the remote host.
func (h *routerHostAccess) PrepareCleanDir(ctx context.Context, remoteDirPath string) error {
	// Remove the dir if it exists.
	exists, err := h.TestPath(ctx, "-d", remoteDirPath)
	if err != nil {
		return errors.Annotate(err, "failed to check if remote dir %q exists", remoteDirPath).Err()
	}
	if exists {
		rmResult := h.Run(ctx, &tlw.RunRequest{
			Command: "rm",
			Args: []string{
				"-r",
				remoteDirPath,
			},
		})
		if rmResult.ExitCode != 0 {
			return errors.Reason("failed to remove existing remote dir %q: got non-zero exit code: %s", remoteDirPath, rmResult.String()).Err()
		}
	}
	mkdirResult := h.Run(ctx, &tlw.RunRequest{
		Command: "mkdir",
		Args: []string{
			"-p",
			remoteDirPath,
		},
	})
	if mkdirResult.ExitCode != 0 {
		return errors.Reason("failed to create new remote dir %q: got non-zero exit code: %s", remoteDirPath, mkdirResult.String()).Err()
	}
	return nil
}
