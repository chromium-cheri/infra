// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
	"infra/cros/recovery/internal/retry"
	"infra/cros/recovery/logger"
)

const (
	DefaultPingCount = 3
)

// IsPingable checks whether the resource is pingable
func IsPingable(ctx context.Context, count int, ping components.Pinger) error {
	err := ping(ctx, count)
	return errors.Annotate(err, "is pingable").Err()
}

// IsNotPingable checks whether the resource is not pingable
func IsNotPingable(ctx context.Context, count int, ping components.Pinger, log logger.Logger) error {
	if err := ping(ctx, count); err != nil {
		log.Debugf("Resource is not pingable, but expected!")
		return nil
	}
	return errors.Reason("not pingable: is pingable").Err()
}

// IsSSHable checks whether the resource is sshable
func IsSSHable(ctx context.Context, run components.Runner) error {
	_, err := run(ctx, time.Minute, "true")
	return errors.Annotate(err, "is sshable").Err()
}

// IsFileSystemWritable confirms the stateful file systems are writable.
//
// The standard linux response to certain unexpected file system errors
// (including hardware errors in block devices) is to change the file
// system status to read-only.  This checks that that hasn't happened.
// The test covers the two file systems that need to be writable for
// critical operations like AU:
//   - The (unencrypted) stateful system which includes /mnt/stateful_partition.
//   - The encrypted stateful partition, which includes /var.
//
// The test doesn't check various bind mounts; those are expected to
// fail the same way as their underlying main mounts.  Whether the
// Linux kernel can guarantee that is untested...
func IsFileSystemWritable(ctx context.Context, run components.Runner, log logger.Logger) error {
	// N.B. Order matters here:  Encrypted stateful is loop-mounted from a file in unencrypted stateful,
	// so we don't test for errors in encrypted stateful if unencrypted fails.
	testDirs := []string{"/mnt/stateful_partition", "/var/tmp"}
	for _, testDir := range testDirs {
		filename := filepath.Join(testDir, "writable_my_test_file")
		command := fmt.Sprintf("touch %s && rm %s", filename, filename)
		if _, err := run(ctx, time.Minute, command); err != nil {
			log.Debugf("Cannot create a file in %s! \n Probably the FS is read-only", testDir)
			return errors.Annotate(err, "file system writable").Err()
		}
	}
	return nil
}

const (
	PingRetryInteval = 5 * time.Second
	SSHRetryInteval  = 10 * time.Second
)

// WaitUntilPingable waiting resource to be pingable.
func WaitUntilPingable(ctx context.Context, waitTime, waitInterval time.Duration, countPerAttempt int, ping components.Pinger, log logger.Logger) error {
	log.Debugf("Start ping for the next %s.", waitTime)
	return retry.WithTimeout(ctx, waitInterval, waitTime, func() error {
		return IsPingable(ctx, countPerAttempt, ping)
	}, "wait to ping")
}

// WaitUntilNotPingable waiting resource to be not pingable.
func WaitUntilNotPingable(ctx context.Context, waitTime, waitInterval time.Duration, countPerAttempt int, ping components.Pinger, log logger.Logger) error {
	return retry.WithTimeout(ctx, waitInterval, waitTime, func() error {
		return IsNotPingable(ctx, countPerAttempt, ping, log)
	}, "wait to be not pingable")
}

// WaitUntilSSHable waiting resource to be sshable.
func WaitUntilSSHable(ctx context.Context, waitTime, waitInterval time.Duration, run components.Runner, log logger.Logger) error {
	log.Debugf("Start SSH check for the next %s.", waitTime)
	return retry.WithTimeout(ctx, waitInterval, waitTime, func() error {
		return IsSSHable(ctx, run)
	}, "wait to ssh access")
}
