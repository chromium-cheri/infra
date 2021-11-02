// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package utils provides general utilities that are useful for other
// packages here, but don't belong within any of these packages.
package utils

import (
	"context"
	"fmt"

	"infra/cros/recovery/tlw"
)

// ConvertServoTopologyItemToString returns a string representation of
// ServoTopologyItem instance.
func ConvertServoTopologyItemToString(c *tlw.ServoTopologyItem) string {
	return fmt.Sprintf("deviceType %q, product %q, serial %q, hub %q, path %q, version %q", c.Type, c.SysfsProduct, c.Serial, c.UsbHubPort, c.SysfsPath, c.FwVersion)
}

// IsServoTopologyItemGood checks whether a ServoTopologyItem has
// minimum required data.
func IsServoTopologyItemGood(ctx context.Context, c *tlw.ServoTopologyItem) bool {
	return c.Serial != "" && c.Type != "" && c.UsbHubPort != ""
}
