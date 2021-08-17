// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/retry"
)

const (
	// Time to wait a rebooting ChromeOS, in seconds.
	normalBootingTime = 480
	// Default reboot command for ChromeOS devices.
	rebootCommand = `sync & sleep 5;
reboot & sleep 60;
reboot -f & sleep 10;
reboot -nf & sleep 10;
telinit 6`
)

// pingExec verifies the DUT is pingable.
func pingExec(ctx context.Context, args *execs.RunArgs) error {
	return retry.WithTimeout(ctx, 20*time.Second, normalBootingTime, func() error {
		return args.Access.Ping(ctx, args.DUT.Name, 2)
	}, "cros dut ping")
}

// sshExec verifies ssh access to the DUT.
func sshExec(ctx context.Context, args *execs.RunArgs) error {
	return retry.WithTimeout(ctx, 20*time.Second, normalBootingTime, func() error {
		if r := args.Access.Run(ctx, args.DUT.Name, "true"); r.ExitCode != 0 {
			return errors.Reason("cros dut ssh access, code: %d, %s", r.ExitCode, r.Stderr).Err()
		}
		return nil
	}, "cros dut ssh access")
}

// rebootExec reboots the cros DUT.
func rebootExec(ctx context.Context, args *execs.RunArgs) error {
	if r := args.Access.Run(ctx, args.DUT.Name, rebootCommand); r.ExitCode != 0 {
		return errors.Reason("cros reboot: failed. Exit:%d, %s", r.ExitCode, r.Stderr).Err()
	}
	return nil
}

// matchOsVersionExec matches cros version from stable-version to version on the device.
func matchOsVersionExec(ctx context.Context, args *execs.RunArgs) error {
	image := args.DUT.StableVersion.CrosImage
	p := strings.Split(image, "/")
	if len(p) < 2 {
		return errors.Reason("match os version: incorrect version %q from stable version", image).Err()
	}
	buildPath, err := releaseBuildPath(ctx, args.DUT.Name, args)
	if err != nil {
		return errors.Annotate(err, "match os version").Err()
	}
	bp := strings.Split(buildPath, "/")
	if len(bp) < 2 {
		return errors.Reason("match os version: incorrect version %q from the DUT ", buildPath).Err()
	}
	expected := p[len(p)-1]
	fromDevice := bp[len(bp)-1]
	if fromDevice != expected {
		return errors.Reason("match os version: mismatch, expected %q, found %q", expected, fromDevice).Err()
	}
	return nil
}

func init() {
	execs.Register("cros_ping", pingExec)
	execs.Register("cros_ssh", sshExec)
	execs.Register("cros_reboot", rebootExec)
	execs.Register("cros_os_version_match", matchOsVersionExec)
}
