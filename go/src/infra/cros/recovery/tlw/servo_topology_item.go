// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tlw provides an abstract representation of the TLW API which is used by recovery
package tlw

import (
	"context"
	"fmt"
)

// String representation of ServoTopologyItem instance
func (c *ServoTopologyItem) String() string {
	return fmt.Sprintf("deviceType %q, product %q, serial %q, hub %q, path %q, version %q", c.Type, c.SysfsProduct, c.Serial, c.UsbHubPort, c.Path, c.Version)
}

// IsGood checks whether a ServoTopologyItem has minimum required
// data.
func (c *ServoTopologyItem) IsGood(ctx context.Context) bool {
	return c.Serial != "" && c.Type != "" && c.UsbHubPort != ""
}
