// Copyright 2022 The Chromium OS Authors. All rights reserved.  Use
// of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package topology

import (
	"context"

	"infra/cros/recovery/tlw"
)

// IsItemGood checks whether a ServoTopologyItem has
// minimum required data.
func IsItemGood(ctx context.Context, c *tlw.ServoTopologyItem) bool {
	return c.Serial != "" && c.Type != "" && c.UsbHubPort != ""
}
