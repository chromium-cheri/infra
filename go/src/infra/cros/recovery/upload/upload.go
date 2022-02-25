// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package upload

import (
	"context"

	"go.chromium.org/luci/common/errors"
)

type Params struct {
	// Dir is the path to the primary directory to offload.
	//
	// Example: /path/to/swarming/logs
	Dir string
	// ExtraDirs are additional directories to offload. The key of each entry in ExtraDirs is appended to GSURL.
	//
	// Example: ("servo", "/path/to/servo-logs") --> gs://path/to/all/logs/servo
	ExtraDirs map[string]string
	// GSURL is the destination path.
	GSURL string
	// UseF20 controls whether to use F20 or not.
	UseF20 bool
}

// Upload a list of directories to Google Storage.
func Upload(ctx context.Context, params *Params) error {
	return errors.Reason("upload: not yet implemented").Err()
}
