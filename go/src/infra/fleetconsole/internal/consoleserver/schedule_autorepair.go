// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"

	"go.chromium.org/luci/grpc/grpcutil"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/libs/fleet/admintask"
	"go.chromium.org/infra/libs/fleet/device"
	"go.chromium.org/infra/libs/fleet/scheduling/schedulers"
	ufsutil "go.chromium.org/infra/unifiedfleet/app/util"
)

const (
	// TODO: b/394429368 - Determine builder and bucket.
	// The shivas command uses flags for bucket and builder with defaults.
	// The Fleet Console RPC should probably allow specifying these, or the backend
	// should use sensible defaults or configuration. For now, using hardcoded defaults
	// similar to shivas.
	builderBucket         = "labpack_runner"
	builderName           = "repair" // TODO: b/432058230 This will be overridden to "verify" if onlyVerify is true (not supported yet)
	fleetConsoleClientTag = "client:fleet-console"
)

func (frontend *FleetConsoleFrontend) ScheduleAutorepair(ctx context.Context, req *fleetconsolerpc.ScheduleAutorepairRequest) (_ *fleetconsolerpc.ScheduleAutorepairResponse, err error) {
	defer func() { err = grpcutil.GRPCifyAndLogErr(ctx, err) }()
	if len(req.UnitNames) == 0 {
		return nil, fmt.Errorf("at least one unit name is required")
	}

	// TODO: phoebetang - remove these checks if checks on initialization are more rigorous
	// https://chromium-review.googlesource.com/c/infra/infra/+/6735702
	bbClient := frontend.bbclient
	if bbClient == nil {
		return nil, fmt.Errorf("buildbucket client is nil")
	}

	adminServiceAddress := frontend.adminServiceAddress
	if adminServiceAddress == "" {
		return nil, fmt.Errorf("admin service address is empty")
	}

	inventoryServiceAddress := frontend.inventoryServiceAddress
	if inventoryServiceAddress == "" {
		return nil, fmt.Errorf("inventory service address is empty")
	}

	inventoryNamespace := frontend.inventoryNamespace
	if inventoryNamespace == "" {
		return nil, fmt.Errorf("inventory namespace is empty")
	}

	ufsClient, err := frontend.ufsClient(ctx, frontend.IsProdEnvironment())
	if err != nil {
		return nil, fmt.Errorf("failed to get ufs client: %w", err)
	}

	cipdVersion := frontend.cipdVersion

	adminClient := &admintask.Client{
		UFSClient:               ufsClient,
		BBClient:                bbClient,
		AdminServiceAddress:     adminServiceAddress,
		InventoryServiceAddress: inventoryServiceAddress,
		InventoryNamespace:      inventoryNamespace,
		Version:                 cipdVersion,
	}

	sessionID := uuid.New().String()
	results := make([]*fleetconsolerpc.ScheduleAutorepairResult, len(req.UnitNames))

	tags := []string{
		fmt.Sprintf("admin-session:%s", sessionID),
		"task:recovery",
		fleetConsoleClientTag,
		fmt.Sprintf("version:%s", frontend.cipdVersion),
	}

	deepRepair := false
	for _, flag := range req.Flags {
		switch flag {
		case fleetconsolerpc.ScheduleAutorepairRequest_DEEP_REPAIR:
			deepRepair = true
		}
	}

	task := admintask.Task{
		UpdateInventory: true,
		ExtraTags:       tags,
		BuilderName:     builderName,
		BuilderBucket:   builderBucket,
	}

	for i, unitName := range req.UnitNames {
		md := metadata.Pairs(ufsutil.Namespace, inventoryNamespace)
		callCtx := metadata.NewOutgoingContext(ctx, md)
		pools, err := device.GetPools(callCtx, ufsClient, unitName)
		if err != nil {
			scheduleResult := &fleetconsolerpc.ScheduleAutorepairResult{
				UnitName: unitName,
				Result: &fleetconsolerpc.ScheduleAutorepairResult_ErrorMessage{
					ErrorMessage: fmt.Sprintf("failed to get pools for device %s: %v", unitName, err),
				},
			}
			results[i] = scheduleResult
			continue
		}
		if len(pools) == 0 {
			scheduleResult := &fleetconsolerpc.ScheduleAutorepairResult{
				UnitName: unitName,
				Result: &fleetconsolerpc.ScheduleAutorepairResult_ErrorMessage{
					ErrorMessage: fmt.Sprintf("no pools found for device %s", unitName),
				},
			}
			results[i] = scheduleResult
			continue
		}

		pool := pools[0]
		schedukeClient, err := schedulers.NewSchedukeClientForAutomation(ctx, pool)
		if err != nil {
			scheduleResult := &fleetconsolerpc.ScheduleAutorepairResult{
				UnitName: unitName,
				Result: &fleetconsolerpc.ScheduleAutorepairResult_ErrorMessage{
					ErrorMessage: fmt.Sprintf("failed to create Scheduke client for device %s: %v", unitName, err),
				},
			}
			results[i] = scheduleResult
			continue
		}

		adminClient.SchedukeClient = schedukeClient
		repairTaskRequest := &admintask.RepairTaskRequest{
			Task:       task,
			UnitName:   unitName,
			DeepRepair: deepRepair,
			OnlyVerify: false, // TODO: b/432058230 add support for onlyVerify on fleet console
		}

		result, err := adminClient.ScheduleRepairTask(callCtx, repairTaskRequest)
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
