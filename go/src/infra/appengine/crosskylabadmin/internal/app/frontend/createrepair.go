// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"fmt"
	"math"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/internal/app/clients"
	"infra/appengine/crosskylabadmin/internal/app/config"
	"infra/appengine/crosskylabadmin/internal/app/frontend/internal/worker"
	"infra/libs/skylab/common/heuristics"
)

const paris = "paris"

// RouteRepairTask routes a repair task for a given bot.
//
// The possible return values are:
// - ""      (for legacy, which is the default)
// - "paris" (for PARIS, which is new)
//
// RouteRepairTask takes as an argument randFloat (which is a float64 in the closed interval [0, 1]).
// This argument is, by design, all the entropy that randFloat will need. Taking this as an argument allows
// RouteRepairTask itself to be deterministic because the caller is responsible for generating the random
// value.
//
// TODO(gregorynisbet): This function is not finished; we need to take the labstation pool into account as well.
// Note that the UFS client can be nil.
func RouteRepairTask(ctx context.Context, botID string, expectedState string, pools []string, randFloat float64) (string, error) {
	if !(0.0 <= randFloat && randFloat <= 1.0) {
		return "", fmt.Errorf("create repair task: randfloat %f is not in [0, 1]", randFloat)
	}
	parisCfg := config.Get(ctx).GetParis()
	labstationRecoveryEnabled := parisCfg.GetEnableLabstationRecovery()
	threshold := parisCfg.GetLabstationRecoveryPermille()
	optinAllLabstations := parisCfg.GetOptinAllLabstations()
	optinLabstationPools := parisCfg.GetOptinLabstationPool()
	if !heuristics.LooksLikeLabstation(botID) {
		logging.Infof(ctx, "non-labstations always use legacy flow")
		return "", nil
	}
	if !labstationRecoveryEnabled {
		logging.Infof(ctx, "labstation recovery is not enabled at all")
		return "", nil
	}
	if threshold == 0 && !optinAllLabstations {
		return "", fmt.Errorf("create repair task: a threshold of zero is inconsistent with optinAllLabstations being unset")
	}
	if labstationRecoveryEnabled {
		// We need to fall back to the old flow when we have not deliberately opted in
		// all labstations and our labstation does not have a pool on the allowlist of pools.
		//
		// For example, if we use "paris-labstation" to mark pools that should use "paris" and
		// `optinLabstationPools` is false, then a labstation with the pool "ordinary-labstation"
		// would use the legacy flow and not the paris flow.
		if isDisjoint(optinLabstationPools, pools) && !optinAllLabstations {
			return "", nil
		}
		// If we make it this far, then it's possible for us to use the new flow.
		// However, we should only actually do it if our value exceeds the threshold.
		myValue := math.Round(1000.0 * randFloat)
		if myValue >= float64(threshold) {
			return paris, nil
		}
	}
	return "", nil
}

// CreateRepairTask kicks off a repair job.
//
// This function will either schedule a legacy repair task or a PARIS repair task.
// Note that the ufs client can be nil.
func CreateRepairTask(ctx context.Context, botID string, expectedState string, pools []string, randFloat float64) (string, error) {
	logging.Infof(ctx, "Creating repair task for %q expected state %q with random input %f", botID, expectedState, randFloat)
	// If we encounter an error picking paris or legacy, do the safe thing and use legacy.
	taskType, err := RouteRepairTask(ctx, botID, expectedState, pools, randFloat)
	if err != nil {
		logging.Infof(ctx, "create repair task: falling back to legacy repair by default: %s", err)
	}
	switch taskType {
	case "paris":
		return createBuildbucketRepairTask(ctx, botID, expectedState)
	default:
		return createLegacyRepairTask(ctx, botID, expectedState)
	}
}

// CreateBuildbucketRepairTask creates a new repair task for a labstation. Not yet implemented.
func createBuildbucketRepairTask(ctx context.Context, botID string, expectedState string) (string, error) {
	logging.Infof(ctx, "Using new repair flow for bot %q", botID)
	return "", fmt.Errorf("not yet implemented")
}

// CreateLegacyRepairTask creates a legacy repair task for a labstation.
func createLegacyRepairTask(ctx context.Context, botID string, expectedState string) (string, error) {
	logging.Infof(ctx, "Using legacy repair flow for bot %q", botID)
	at := worker.AdminTaskForType(ctx, fleet.TaskType_Repair)
	sc, err := clients.NewSwarmingClient(ctx, config.Get(ctx).Swarming.Host)
	if err != nil {
		return "", errors.Annotate(err, "failed to obtain swarming client").Err()
	}
	cfg := config.Get(ctx)
	taskURL, err := runTaskByBotID(ctx, at, sc, botID, expectedState, cfg.Tasker.BackgroundTaskExpirationSecs, cfg.Tasker.BackgroundTaskExecutionTimeoutSecs)
	if err != nil {
		return "", errors.Annotate(err, "fail to create repair task for %s", botID).Err()
	}
	return taskURL, nil
}

// IsRecoveryEnabledForLabstation returns whether recovery is enabled for labstations.
// TODO(gregorynisbet): Expand this to take into account other relevant factors like the pools that the labstation is in.
func isRecoveryEnabledForLabstation(ctx context.Context) bool {
	enabled := true
	enabled = enabled && config.Get(ctx).GetParis().GetEnableLabstationRecovery()
	return enabled
}

// IsDisjoint returns true if and only if two sequences have no elements in common.
func isDisjoint(a []string, b []string) bool {
	bMap := make(map[string]bool, len(b))
	for _, item := range b {
		bMap[item] = true
	}
	for _, item := range a {
		if bMap[item] {
			return false
		}
	}
	return true
}
