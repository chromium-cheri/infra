// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

func repairCbi(ctx context.Context, info *execs.ExecInfo) error {
	log.Infof(ctx, "Repair CBI Wowza")
	return nil
}

func init() {
	execs.Register("cros_cbi", repairCbi)
}
