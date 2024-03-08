// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package cron

import (
	"context"
	"time"

	"infra/cmd/bots_regulator/internal/regulator"
	"infra/cmd/bots_regulator/internal/util"

	"go.chromium.org/luci/common/logging"
)

// Regulate is BotsRegulator main flow.
// It fetches available DUTs from UFS based on specific filters
// and sends out the result to a predefined Bots Provider Interface.
func Regulate(ctx context.Context, opts *regulator.RegulatorOptions) error {
	start := time.Now()
	defer func() {
		elapsed := time.Now().Sub(start)
		logging.Infof(ctx, "Ending Regulate cron flow after: %v", elapsed)
	}()
	logging.Infof(ctx, "Starting Regulate cron flow.")

	r := regulator.NewRegulator(opts)
	lses, err := r.FetchDUTsByHive(ctx)
	if err != nil {
		return err
	}

	hns, err := util.CutHostnames(lses)
	if err != nil {
		return err
	}

	err = r.UpdateConfig(ctx, hns)
	if err != nil {
		return err
	}
	return nil
}
