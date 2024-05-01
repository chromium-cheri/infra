// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// package migrator defines the CloudBots migration main flow.
package migrator

import (
	"context"
	"math"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/config/cfgclient"

	"infra/cros/botsregulator/internal/clients"
	"infra/cros/botsregulator/internal/regulator"
	"infra/cros/botsregulator/protos"
	ufspb "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// migrationFile is the the name of the CloudBots migration file.
const migrationFile = "migration.cfg"

// migrationState represents a state of the migration where
// Cloudbots shows the machineLSEs with a cloudbots hive.
// Drone shows the machineLses with a non-cloudbots hive.
type migrationState struct {
	Cloudbots []string
	Drone     []string
}

// mergedMachine represents a fusion between a machineLSE and its underlying machine.
type mergedMachine struct {
	Board     string
	Model     string
	MachineID string
	LseID     string
	Hive      string
}

// boardToModelsToState represents the current migration state for a specific board/model.
type boardToModelsToState map[string]map[string]*migrationState

type migrator struct {
	ufsClient clients.UFSClient
}

func NewMigrator(ctx context.Context, r *regulator.RegulatorOptions) (*migrator, error) {
	logging.Infof(ctx, "creating migrator \n")
	uc, err := clients.NewUFSClient(ctx, r.UFS)
	if err != nil {
		return nil, err
	}
	return &migrator{
		ufsClient: uc,
	}, nil
}

// GetMigrationConfig fetches CloudBots migration file from luci-config.
func (m *migrator) GetMigrationConfig(ctx context.Context) (*protos.Migration, error) {
	logging.Infof(ctx, "fetching migration file: %s \n", migrationFile)
	out := &protos.Migration{}
	// err := cfgclient.Get(ctx, "services/${appid}", migrationFile, cfgclient.ProtoText(out), nil)
	err := cfgclient.Get(ctx, "services/bots-regulator-dev", migrationFile, cfgclient.ProtoText(out), nil)
	if err != nil {
		return nil, errors.Annotate(err, "could not fetch migration file").Err()
	}
	return out, nil
}

// FetchSFOMachines only returns the machines located in sfo36/em25.
func (m *migrator) FetchSFOMachines(ctx context.Context) ([]*ufspb.Machine, error) {
	logging.Infof(ctx, "fetching machines in SFO36")
	ctx = clients.SetUFSNamespace(ctx, "os")
	// TODO(b/328443703): Handle pagination. Current max value: 1000.
	res, err := m.ufsClient.ListMachines(ctx, &ufsAPI.ListMachinesRequest{
		PageSize: 1000,
		Filter:   "zone=ZONE_SFO36_OS",
	})
	if err != nil {
		return nil, err
	}
	return res.GetMachines(), nil
}

// FetchSFOMachineLSEs only returns the non-cloudbots machineLSEs located in sfo36/em25.
// Currently all non-satlab and non-cloudbots machineLSEs have an empty hive.
// The filter: hive= & zone=ZONE_SFO36_OS should accurately represents drone-queen e hive.
// However this is contingent on machinelse's hive staying empty.
// TODO(b/338233053): Change to "hive=e" after we backfilled hive data,
// this means not relying on real datastore stored hive data instead of drone-queen processed hive data.
func (m *migrator) FetchSFOMachineLSEs(ctx context.Context) ([]*ufspb.MachineLSE, error) {
	return m.fetchMachineLSEs(ctx, "hive= & zone=ZONE_SFO36_OS")
}

// FetchSFOMachineLSEs only returns the machineLSEs with hive CloudBots.
func (m *migrator) FetchCloudBotsMachineLSEs(ctx context.Context) ([]*ufspb.MachineLSE, error) {
	return m.fetchMachineLSEs(ctx, "hive=cloudbots & zone=ZONE_SFO36_OS")
}

// fetchMachineLSEs returns machineLSEs based on a filter.
func (m *migrator) fetchMachineLSEs(ctx context.Context, filter string) ([]*ufspb.MachineLSE, error) {
	logging.Infof(ctx, "fetching machineLSEs with filter: %v", filter)
	ctx = clients.SetUFSNamespace(ctx, "os")
	// TODO(b/328443703): Handle pagination. Current max value: 1000.
	res, err := m.ufsClient.ListMachineLSEs(ctx, &ufsAPI.ListMachineLSEsRequest{
		PageSize: 1000,
		Filter:   filter,
	})
	if err != nil {
		return nil, err
	}
	return res.GetMachineLSEs(), nil
}

// ReconciliateMachines merges machines and machinesLSEs into mergedMachines.
func (m *migrator) ReconciliateMachines(ctx context.Context, mcs []*ufspb.Machine, clses, sflses []*ufspb.MachineLSE) (map[string]*mergedMachine, error) {
	logging.Infof(ctx, "reconciliating machines and machineLSEs")
	mergedMachines := make(map[string]*mergedMachine, len(mcs))
	for _, mc := range mcs {
		sm := &mergedMachine{}
		sm.Board = mc.GetChromeosMachine().GetBuildTarget()
		sm.Model = mc.GetChromeosMachine().GetModel()
		sm.MachineID = ufsUtil.RemovePrefix(mc.GetName())
		mergedMachines[sm.MachineID] = sm
	}
	for _, clse := range clses {
		for _, machine := range clse.GetMachines() {
			sm, ok := mergedMachines[machine]
			if !ok {
				// Should not happen. These lses are filtered by sfo36 zone.
				logging.Errorf(ctx, "reconcilateMachines: machine %s from lse %v is not present in sfo machine set", machine, clse.GetName())
				continue
			}
			sm.LseID = ufsUtil.RemovePrefix(clse.GetName())
			sm.Hive = clse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetHive()
		}
	}
	for _, sflse := range sflses {
		for _, machine := range sflse.GetMachines() {
			sm, ok := mergedMachines[machine]
			if !ok {
				// Should not happen. These lses are filtered by sfo36 zone.
				logging.Errorf(ctx, "reconcilateMachines: machine %s from lse %v is not present in sfo machine set", machine, sflse.GetName())
				continue
			}
			logging.Infof(ctx, "at least once...")
			sm.LseID = ufsUtil.RemovePrefix(sflse.GetName())
			sm.Hive = sflse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetHive()
		}
	}
	return mergedMachines, nil
}

// ComputeBoardToModelsToState returns the current state of the LSEs in the form of boardToModelsToState.
func (m *migrator) ComputeBoardToModelsToState(ctx context.Context, searchable *configSearchable, mms map[string]*mergedMachine) boardToModelsToState {
	logging.Infof(ctx, "computing BoardToModelsToMachines")
	bms := make(boardToModelsToState)
	for _, sm := range mms {
		if sm.LseID == "" {
			logging.Infof(ctx, "no machineLSE found for machine: %s; skipping", sm.MachineID)
			continue
		}
		if _, ok := searchable.overrideDUTs[sm.LseID]; ok {
			logging.Infof(ctx, "machineLSE: %s found in exclude_duts in %s; skipping", sm.LseID, migrationFile)
			continue
		}
		// First time seeing this board.
		if _, ok := bms[sm.Board]; !ok {
			bms[sm.Board] = make(map[string]*migrationState)
		}
		// First time seeing this model.
		if _, ok := bms[sm.Board][sm.Model]; !ok {
			bms[sm.Board][sm.Model] = &migrationState{}
		}
		// Split based on hive for easy computation.
		if sm.Hive == "cloudbots" {
			bms[sm.Board][sm.Model].Cloudbots = append(bms[sm.Board][sm.Model].Cloudbots, sm.LseID)
		} else {
			bms[sm.Board][sm.Model].Drone = append(bms[sm.Board][sm.Model].Drone, sm.LseID)
		}
	}
	return bms
}

// ComputeNextMigrationState returns 2 slices of machineLSEs to be migrated/rolled backed based on the config file provided.
// This function does not filter out DUTs. The DUT exclusion happens earlier in the flow.
func (m *migrator) ComputeNextMigrationState(ctx context.Context, bms boardToModelsToState, cs *configSearchable) *migrationState {
	logging.Infof(ctx, "computing the next migration state")
	// MachinesLSEs to be converted to CloudBots or Drone.
	migrationNext := &migrationState{}
	for board, models := range bms {
		for model, state := range models {
			// Check model override.
			if _, ok := cs.overrideModels[board]; ok {
				if amount, ok := cs.overrideModels[board][model]; ok {
					computeNextModelState(ctx, model, amount, state, migrationNext)
					continue
				}
			}
			if amount, ok := cs.overrideBoards[board]; ok {
				// Check low risk model override.
				computeNextModelState(ctx, model, amount, state, migrationNext)
			} else if _, ok := cs.overrideLowRisks[model]; ok {
				// Check low risk model override.
				computeNextModelState(ctx, model, cs.lowRiskAmount, state, migrationNext)
			} else {
				// No override.
				computeNextModelState(ctx, model, cs.generalAmount, state, migrationNext)
			}
		}
	}
	return migrationNext
}

// computeNextModelState computes the DUTs to migrate/roll back
// based on a target percentage of CloudBots DUTs and a current state.
// This results in appending DUTs to nextState.
// These DUTs will get their hive switch further down.
func computeNextModelState(ctx context.Context, model string, target int32, currentState, nextState *migrationState) {
	totalDUTs := float64(len(currentState.Cloudbots) + len(currentState.Drone))
	targetPercentage := float64(target)
	// Number of CloudBots DUTs for this model expected after this migration iteration.
	cloudbotsAmount := math.Ceil((targetPercentage * totalDUTs) / 100)
	diff := len(currentState.Cloudbots) - int(cloudbotsAmount)
	if diff == 0 {
		logging.Infof(ctx, "computeModelState: no change for model %s; skipping", model)
	} else if diff < 0 {
		ncb := currentState.Drone[:int(math.Abs(float64(diff)))]
		nextState.Cloudbots = append(nextState.Cloudbots, ncb...)
		logging.Infof(ctx, "computeModelState: adding %v to CloudBots", ncb)
	} else {
		nsf := currentState.Cloudbots[:int(math.Abs(float64(diff)))]
		nextState.Drone = append(nextState.Drone, nsf...)
		logging.Infof(ctx, "computeModelState: adding %v to SFO36", nsf)
	}
}

// RunBatchUpdate calls ufs to update all the hive of the machineLSEs in migration state.
func (m *migrator) RunBatchUpdate(ctx context.Context, migrationNext *migrationState) error {
	logging.Infof(ctx, "starting batch update for cloudBots")
	for _, cb := range migrationNext.Cloudbots {
		req := clients.InitializeUpdateDUTRequest(cb, "cloudbots")
		ctx = clients.SetUFSNamespace(ctx, "os")
		_, err := m.ufsClient.UpdateMachineLSE(ctx, req)
		// TODO(b/338242933): Add multi error.
		if err != nil {
			return err
		}
	}
	logging.Infof(ctx, "starting batch update for drone")
	for _, drone := range migrationNext.Drone {
		req := clients.InitializeUpdateDUTRequest(drone, "e")
		ctx = clients.SetUFSNamespace(ctx, "os")
		_, err := m.ufsClient.UpdateMachineLSE(ctx, req)
		// TODO(b/338242933): Add multi error.
		if err != nil {
			return err
		}
	}
	return nil
}
