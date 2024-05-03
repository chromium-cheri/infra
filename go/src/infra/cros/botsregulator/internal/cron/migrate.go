// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cron

import (
	"context"

	"go.chromium.org/luci/common/logging"

	"infra/cros/botsregulator/internal/migrator"
	"infra/cros/botsregulator/internal/regulator"
)

func Migrate(ctx context.Context, r *regulator.RegulatorOptions) error {
	m, err := migrator.NewMigrator(ctx, r)
	if err != nil {
		return err
	}
	cfg, err := m.GetMigrationConfig(ctx)
	if err != nil {
		return err
	}
	logging.Infof(ctx, "migration config: %v \n", cfg)
	cs := migrator.NewConfigSearchable(ctx, cfg.Config)
	logging.Infof(ctx, "config searchable: %v \n", cs)
	mcs, err := m.FetchSFOMachines(ctx)
	if err != nil {
		return err
	}
	clses, err := m.FetchCloudBotsMachineLSEs(ctx)
	if err != nil {
		return err
	}
	sflses, err := m.FetchSFOMachineLSEs(ctx)
	if err != nil {
		return err
	}
	sms, err := m.ReconciliateMachines(ctx, mcs, clses, sflses)
	if err != nil {
		return err
	}
	bms := m.ComputeBoardToModelsToState(ctx, cs, sms)
	if err != nil {
		return err
	}
	ms := m.ComputeNextMigrationState(ctx, bms, cs)
	logging.Infof(ctx, "ms: %v", ms)
	err = m.RunBatchUpdate(ctx, ms)
	if err != nil {
		return err
	}
	return nil
}
