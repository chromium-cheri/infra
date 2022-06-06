// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"github.com/maruel/subcommands"
)

// GetChromeOSDeviceData calls the GetMachineLSE RPC of UFS the way that CrOSSkylabAdmin would.
var GetChromeOSDeviceData = &subcommands.Command{
	UsageLine: `get-cros`,
	ShortDesc: `Get the ChromeOS device data`,
	CommandRun: func() subcommands.CommandRun {
		// Not yet implemented
		return nil
	},
}
