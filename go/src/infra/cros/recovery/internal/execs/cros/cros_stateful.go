// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
)

// matchStatefullWithOSExec validates that the stateful and OS are the correct pair that works.
func matchStatefullWithOSExec(ctx context.Context, info *execs.ExecInfo) error {
	// TODO(b:232147693): Implement target logic. More detail in the bug.
	run := info.DefaultRunner()
	_, err := run(ctx, time.Minute, "true")
	return errors.Annotate(err, "match stateful with OS").Err()
}

func init() {
	execs.Register("cros_match_statefull_with_os", matchStatefullWithOSExec)
}
