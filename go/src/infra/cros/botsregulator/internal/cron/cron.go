// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cron defines the service's cron job.
package cron

import (
	"context"
	"infra/cros/botsregulator/internal/regulator"

	"go.chromium.org/luci/common/logging"
)

func Regulate(ctx context.Context, opts *regulator.RegulatorOptions) error {
	r := regulator.NewRegulator(opts)
	logging.Infof(ctx, "current flags: %+v", r)
	return nil
}
