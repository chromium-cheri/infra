// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package cron defines the service's cron job.
package cron

import (
	"context"

	"go.chromium.org/luci/common/logging"

	"infra/cros/botsregulator/internal/regulator"
	ufspb "infra/unifiedfleet/api/v1/models"
)

// Regulate is BotsRegulator main flow.
// It fetches available DUTs from UFS based on specific filters
// and sends out the result to a predefined Bots Provider Interface.
func Regulate(ctx context.Context, opts *regulator.RegulatorOptions, l *LastSeenInfo) error {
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
	digest := buildDigest(lses, sus)
	if l.WasSeen(digest) && !l.IsExpired() {
		logging.Infof(ctx, "cached UFS data is still valid; exiting early")
		return nil
	}
	logging.Infof(ctx, "cache is stale; running fully,\n")
	dbs, err := r.ListAllDroneBots(ctx)
	if err != nil {
		return err
	}
	ad, dd := r.ConsolidateAvailableDUTs(ctx, dbs, lses, sus)
	logging.Infof(ctx, "available DUTs: %v\n", ad)
	err = r.UpdateConfig(ctx, ad)
	if err != nil {
		return err
	}
	// Do not update cache if there are DUTs pending Drone Swarming bot termination.
	if len(dd) == 0 {
		l.MarkAsSeen(digest)
	}
	logging.Infof(ctx, "ending regulate-bots")
	return nil
}

// buildDigest returns a digest of the UFS data.
// This digest is used to avoid unnecessary cron runs.
func buildDigest(lses []*ufspb.MachineLSE, sus []*ufspb.SchedulingUnit) []byte {
	var digest []byte
	for _, lse := range lses {
		digest = append(digest, []byte(lse.String())...)
	}
	for _, su := range sus {
		digest = append(digest, []byte(su.String())...)
	}
	return digest
}
