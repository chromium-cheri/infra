// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package admintask provides functions for scheduling admin tasks.
package admintask

import (
	"context"
	"go.chromium.org/infra/libs/skylab/buildbucket"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
	"google.golang.org/grpc/metadata"
)

// GetBuilderAndTaskName returns the builder and task name for a given repair task options
func GetBuilderAndTaskName(bbBuilder string, onlyVerify bool, deepRepair bool) (string, string) {
	builderName := bbBuilder
	if onlyVerify {
		builderName = "verify"
	}
	taskName := string(buildbucket.Recovery)
	if deepRepair {
		taskName = string(buildbucket.DeepRecovery)
	}
	return builderName, taskName
}

// GetHive returns hive for a host in UFS
func GetHive(ctx context.Context, ic ufsAPI.FleetClient, hostname string) string {
	dut, err := ic.GetMachineLSE(ctx, &ufsAPI.GetMachineLSERequest{
		Name: ufsUtil.AddPrefix(ufsUtil.MachineLSECollection, hostname),
	})
	// If DUT doesn't exist, just return empty hive as the job won't be triggered anyway
	if err != nil {
		return ""
	}
	return ufsUtil.GetHiveForDut(hostname, dut.GetChromeosMachineLse().GetDeviceLse().GetDut().GetHive())
}

// ReadContextNamespace read namespace value from the context
func ReadContextNamespace(ctx context.Context, defaultValue string) string {
	md, ok := metadata.FromOutgoingContext(ctx)
	if ok {
		for _, v := range md.Get(ufsUtil.Namespace) {
			if v != "" {
				return v
			}
		}
	}
	return defaultValue
}
