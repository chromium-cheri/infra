// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
	"infra/cros/recovery/internal/retry"
	"infra/cros/recovery/logger"
)

const (
	defaultPingCount = 3
)

// IsPingable checks whether the resource is pingable
func IsPingable(ctx context.Context, ping components.Pinger) error {
	err := ping(ctx, defaultPingCount)
	return errors.Annotate(err, "is pingable").Err()
}

// IsSSHable checks whether the resource is sshable
func IsSSHable(ctx context.Context, run components.Runner) error {
	_, err := run(ctx, time.Minute, "true")
	return errors.Annotate(err, "is sshable").Err()
}

const (
	pingAttemptInteval = 5 * time.Second
	sshAttemptInteval  = 10 * time.Second
)

// WaitUntilPingable waiting resource to be pingable.
func WaitUntilPingable(ctx context.Context, waitTime time.Duration, ping components.Pinger, log logger.Logger) error {
	log.Debug("Start ping for the next %s.", waitTime)
	return retry.WithTimeout(ctx, pingAttemptInteval, waitTime, func() error {
		return IsPingable(ctx, ping)
	}, "wait to ping")
}

// WaitUntilSSHable waiting resource to be sshable.
func WaitUntilSSHable(ctx context.Context, waitTime time.Duration, run components.Runner, log logger.Logger) error {
	log.Debug("Start SSH check for the next %s.", waitTime)
	return retry.WithTimeout(ctx, sshAttemptInteval, waitTime, func() error {
		return IsSSHable(ctx, run)
	}, "wait to ssh access")
}
