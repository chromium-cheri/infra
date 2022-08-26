// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"

	"infra/cros/recovery/internal/execs"
)

// TODO(b/235000813) Implement
func cbiIsPresent(ctx context.Context, info *execs.ExecInfo) error {
	return nil
}

// TODO(b/235000813) Implement
func repairCbi(ctx context.Context, info *execs.ExecInfo) error {
	return nil
}

func init() {
	execs.Register("repair_cbi", repairCbi)
	execs.Register("cbi_is_present", cbiIsPresent)
}
