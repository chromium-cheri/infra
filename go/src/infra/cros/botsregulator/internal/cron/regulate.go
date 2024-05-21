// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cron defines the service's cron job.
package cron

import (
	"context"

	"go.chromium.org/luci/common/logging"

	"infra/cros/botsregulator/internal/cache"
	"infra/cros/botsregulator/internal/regulator"
)

// machineLSEsKey is the key used to cache the MachineLSEs.
const machineLSEsKey = "machineLSEs"

// schedulingUnitsKey is the key used to cache the Scheduling Units.
const schedulingUnitsKey = "schedulingUnits"

// Regulate is BotsRegulator main flow.
// It fetches available DUTs from UFS based on specific filters
// and sends out the result to a predefined Bots Provider Interface.
func Regulate(ctx context.Context, opts *regulator.RegulatorOptions) error {
	logging.Infof(ctx, "starting regulate-bots")
	r, err := regulator.NewRegulator(ctx, opts)
	if err != nil {
		return err
	}
	lses, err := r.ListAllMachineLSEsByHive(ctx)
	if err != nil {
		return err
	}
	if len(lses) == 0 {
		logging.Infof(ctx, "no lse found; exiting early")
		return nil
	}
	logging.Infof(ctx, "lses: %v\n", lses)
	sus, err := r.ListAllSchedulingUnits(ctx)
	if err != nil {
		return err
	}
	isLSEsStale := cache.IsCacheStale(ctx, machineLSEsKey, lses...)
	isSUSStale := cache.IsCacheStale(ctx, schedulingUnitsKey, sus...)
	// Exciting early only if both MachineLSEs and Scheduling Units
	//  are similar to their corresponding cache entries.
	if !isLSEsStale && !isSUSStale {
		logging.Infof(ctx, "MachineLSEs and Scheduling Units are up to date; exiting early")
		return nil
	}
	dbs, err := r.ListAllDroneBots(ctx)
	if err != nil {
		return err
	}
	ad := r.ConsolidateAvailableDUTs(ctx, dbs, lses, sus)
	logging.Infof(ctx, "available DUTs: %v\n", ad)
	err = r.UpdateConfig(ctx, ad)
	if err != nil {
		return err
	}
	logging.Infof(ctx, "ending regulate-bots")
	return nil
}
