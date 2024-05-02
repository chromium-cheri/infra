// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package migrator defines the CloudBots migration main flow.
package migrator

import (
	"context"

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

// mergedMachine represents a fusion between a machineLSE and its underlying machine.
type mergedMachine struct {
	board     string
	model     string
	machineID string
	lseID     string
	hive      string
}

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
	err := cfgclient.Get(ctx, "services/${appid}", migrationFile, cfgclient.ProtoText(out), nil)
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
// this means relying on real datastore stored hive data instead of drone-queen processed hive data.
func (m *migrator) FetchSFOMachineLSEs(ctx context.Context) ([]*ufspb.MachineLSE, error) {
	return m.fetchMachineLSEs(ctx, "hive= & zone=ZONE_SFO36_OS")
}

// FetchSFOMachineLSEs only returns the machineLSEs with hive CloudBots in sfo36/em25.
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
		sm.board = mc.GetChromeosMachine().GetBuildTarget()
		sm.model = mc.GetChromeosMachine().GetModel()
		sm.machineID = ufsUtil.RemovePrefix(mc.GetName())
		mergedMachines[sm.machineID] = sm
	}
	for _, clse := range clses {
		for _, machine := range clse.GetMachines() {
			sm, ok := mergedMachines[machine]
			if !ok {
				// Should not happen. These lses are filtered by sfo36 zone.
				logging.Errorf(ctx, "reconcilateMachines: machine %s from lse %v is not present in sfo machine set", machine, clse.GetName())
				continue
			}
			sm.lseID = ufsUtil.RemovePrefix(clse.GetName())
			sm.hive = clse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetHive()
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
			sm.lseID = ufsUtil.RemovePrefix(sflse.GetName())
			sm.hive = sflse.GetChromeosMachineLse().GetDeviceLse().GetDut().GetHive()
		}
	}
	return mergedMachines, nil
}
