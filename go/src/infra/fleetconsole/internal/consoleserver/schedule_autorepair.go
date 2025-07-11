// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"fmt"
	"strings"

	"go.chromium.org/infra/libs/fleet/admintask"
	"go.chromium.org/luci/grpc/grpcutil"
)

func (frontend *FleetConsoleFrontend) ScheduleAutorepair(ctx context.Context, req *fleetconsolerpc.ScheduleAutorepairRequest) (_ *fleetconsolerpc.ScheduleAutorepairResponse, err error) {
	defer func() { err = grpcutil.GRPCifyAndLogErr(ctx, err) }()
	if len(req.UnitNames) == 0 {
		return nil, fmt.Errorf("at least one unit name is required")
	}

	ufsClient, err := frontend.ufsClient(ctx, frontend.IsProdEnvironment())
	if err != nil {
		return nil, fmt.Errorf("failed to get ufs client: %w", err)
	}
	// TODO: b/394429368 - Determine how to get the Scheduke client here.
	// The admintask.Client needs a SchedukeClient. In shivas, this is obtained
	// via utils.SchedukeClient which requires auth options and the DUT name.
	// The Fleet Console backend will need a way to get a Scheduke client,
	// potentially one per request or a factory function. For now, we'll pass nil
	// and rely on the admintask library to handle it if the builder doesn't use Scheduke.
	// A proper solution might involve passing an auth.Authenticator or similar
	// to the FleetConsoleFrontend and using it here.
	var schedukeClient admintask.SchedukeClient

	adminClient := &admintask.Client{
		UFSClient:               ufsClient,
		BBClient:                frontend.bbclient,
		SchedukeClient:          schedukeClient,
		AdminServiceAddress:     frontend.adminServiceAddress,
		InventoryServiceAddress: frontend.inventoryServiceAddress,
		InventoryNamespace:      frontend.inventoryNamespace,
		Version:                 frontend.cipdVersion,
	}

	sessionID := uuid.New().String()
	results := make([]*fleetconsolerpc.ScheduleAutorepairResult, len(req.UnitNames))

	tags := []string{
		fmt.Sprintf("admin-session:%s", sessionID),
		"task:recovery",
		// TODO: Add a tag to identify the caller as Fleet Console
		fmt.Sprintf("version:%s", frontend.cipdVersion),
	}

	deepRepair := false
	for _, flag := range req.Flags {
		switch flag {
		case fleetconsolerpc.ScheduleAutorepairRequest_DEEP_REPAIR:
			deepRepair = true
		}
	}

	// TODO: b/394429368 - Determine builder and bucket.
	// The shivas command uses flags for bucket and builder with defaults.
	// The Fleet Console RPC should probably allow specifying these, or the backend
	// should use sensible defaults or configuration. For now, using hardcoded defaults
	// similar to shivas.
	builderBucket := "labpack_runner"
	builderName := "repair" // This will be overridden to "verify" if onlyVerify is true (not supported yet)
	task := admintask.Task{
		UpdateInventory: true,
		ExtraTags:       tags,
		BuilderName:     builderName,
		BuilderBucket:   builderBucket,
	}
	for i, unitName := range req.UnitNames {
		repairTaskRequest := &admintask.RepairTaskRequest{
			Task:       task,
			UnitName:   unitName,
			DeepRepair: deepRepair,
			OnlyVerify: false, // TODO: add support for onlyVerify on fleet console
		}
		result, err := adminClient.ScheduleRepairTask(ctx, repairTaskRequest)
		scheduleResult := &fleetconsolerpc.ScheduleAutorepairResult{
			UnitName: unitName,
		}
		if err != nil {
			scheduleResult.Result = &fleetconsolerpc.ScheduleAutorepairResult_ErrorMessage{
				ErrorMessage: err.Error(),
			}
		} else {
			scheduleResult.Result = &fleetconsolerpc.ScheduleAutorepairResult_TaskUrl{
				TaskUrl: result.TaskURL,
			}
		}
		results[i] = scheduleResult
	}

	return &fleetconsolerpc.ScheduleAutorepairResponse{
		SessionId: sessionID,
		Results:   results,
	}, nil
}
