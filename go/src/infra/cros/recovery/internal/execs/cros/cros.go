// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

const (
	// Deafult reboot command for ChromeOS devices.
	RebootCommand = `sync & sleep 5;
reboot & sleep 60;
reboot -f & sleep 10;
reboot -nf & sleep 10;
telinit 6`
)

// ReleaseBuildPath reads release build path from lsb-release.
func ReleaseBuildPath(ctx context.Context, resource string, a tlw.Access) (string, error) {
	// lsb-release is set of key=value so we need extact right part from it.
	//  E.g.: CHROMEOS_RELEASE_BUILDER_PATH=board-release/R99-9999.99.99
	r := a.Run(ctx, resource, "cat /etc/lsb-release | grep CHROMEOS_RELEASE_BUILDER_PATH")
	if r.ExitCode != 0 {
		return "", errors.Reason("release build path: fail. exit:%d, %s", r.ExitCode, r.Stderr).Err()
	}
	log.Debug(ctx, "Read value: %q.", r.Stdout)
	pairs := strings.Split(strings.TrimRight(r.Stdout, "\n"), "=")
	if len(pairs) != 2 {
		return "", errors.Reason("release build path: unexpected received more %d parts after spplit value %q by '='", len(pairs), r.Stdout).Err()
	}
	return pairs[1], nil
}

// GetUptime reads and return uptime of resource.
func GetUptime(ctx context.Context, resource string, a tlw.Access) (*time.Duration, error) {
	// Received value represent two parts where we interested in the first part.
	//  E.g.: 683503.88 1003324.85
	r := a.Run(ctx, resource, "cat /proc/uptime")
	if r.ExitCode != 0 {
		return nil, errors.Reason("get uptime: fail. exit:%d, %s", r.ExitCode, r.Stderr).Err()
	}
	log.Debug(ctx, "Read value: %q.", r.Stdout)
	parts := strings.Split(r.Stdout, " ")
	if len(parts) != 2 || parts[0] == "" {
		return nil, errors.Reason("get uptime: received incorrect format of data %q", r.Stdout).Err()
	}
	dur, err := time.ParseDuration(fmt.Sprintf("%ss", parts[0]))
	return &dur, errors.Annotate(err, "get uptime").Err()
}

// IsProvisioningInRunning tells if provisioning is running on resource.
func IsProvisioningInRunning(ctx context.Context, resource string, a tlw.Access) bool {
	// If provisioning is running it will have result will success, if not then it is not running.
	// E.g.:
	//       localhost ~ # pgrep -f quick-provision |grep -v $$
	//       7754
	//       7756
	r := a.Run(ctx, resource, "pgrep -f quick-provision | grep -v $$")
	if r.ExitCode == 0 {
		log.Debug(ctx, "Provisioning is running.")
		return true
	}
	log.Debug(ctx, "Provisioning is not running.")
	return true
}
