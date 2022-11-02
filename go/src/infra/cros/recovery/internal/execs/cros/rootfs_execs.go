// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components/cros"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// verifyRootfsIsUsingVerity confirms that rootfs is using verity
func verifyRootfsIsUsingVerity(ctx context.Context, info *execs.ExecInfo) error {
	r := info.DefaultRunner()
	rfsv, err := cros.ISRootFSVerityEnabled(ctx, r)
	if err != nil {
		return errors.Annotate(err, "Failed to get RootFS info").Err()
	}
	log.Infof(ctx, "RootFS verity: %v", rfsv)
	if !rfsv {
		return errors.Reason("RootFS not on fs-verity").Err()
	}
	return nil
}

func init() {
	execs.Register("cros_verify_rootfs_verity", verifyRootfsIsUsingVerity)
}
