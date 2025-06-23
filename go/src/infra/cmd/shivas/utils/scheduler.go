// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package utils contains utility functions for Shivas.
package utils

import (
	"context"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/libs/fleet/device"
	schedulingapi "go.chromium.org/infra/libs/fleet/scheduling/api"
	"go.chromium.org/infra/libs/fleet/scheduling/schedulers"
	"go.chromium.org/infra/libs/skylab/common/heuristics"
)

// SchedukeClient initializes a Scheduke client for CLI use.
func SchedukeClient(ctx context.Context, gpc device.GetPoolsClient, authOpts auth.Options, host string) (schedulingapi.TaskSchedulingAPI, error) {
	host = heuristics.NormalizeBotNameToDeviceName(host)
	pools, err := device.GetPools(ctx, gpc, host)
	if err != nil {
		return nil, errors.Fmt("getting pools for device %s: %w", host, err)
	}
	if len(pools) == 0 {
		return nil, errors.Fmt("found no pool for device %s", host)
	}
	sc, err := schedulers.NewSchedukeClientForCLI(ctx, pools[0], authOpts)
	if err != nil {
		return nil, errors.Fmt("initializing Scheduke client: %w", err)
	}
	return sc, nil
}
