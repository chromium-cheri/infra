// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"

	fleet "infra/unifiedfleet/api/v1/proto"
	fleetds "infra/unifiedfleet/app/model/datastore"
	"infra/unifiedfleet/app/model/registration"
)

// CreateMachine creates a new machine in datastore.
//
// Checks if the resources referenced by the Machine input already exists
// in the system before creating a new Machine
func CreateMachine(ctx context.Context, machine *fleet.Machine) (*fleet.Machine, error) {
	err := ValidateMachine(ctx, machine)
	if err != nil {
		return nil, err
	}
	return registration.CreateMachine(ctx, machine)
}

// UpdateMachine updates machine in datastore.
//
// Checks if the resources referenced by the Machine input already exists
// in the system before updating a Machine
func UpdateMachine(ctx context.Context, machine *fleet.Machine) (*fleet.Machine, error) {
	err := ValidateMachine(ctx, machine)
	if err != nil {
		return nil, err
	}
	return registration.UpdateMachine(ctx, machine)
}

// GetMachine returns machine for the given id from datastore.
func GetMachine(ctx context.Context, id string) (*fleet.Machine, error) {
	return registration.GetMachine(ctx, id)
}

// ListMachines lists the machines
func ListMachines(ctx context.Context, pageSize int32, pageToken string) ([]*fleet.Machine, string, error) {
	return registration.ListMachines(ctx, pageSize, pageToken)
}

// GetAllMachines returns all machines in datastore.
func GetAllMachines(ctx context.Context) (*fleetds.OpResults, error) {
	return registration.GetAllMachines(ctx)
}

// DeleteMachine deletes the machine in datastore
//
// For referential data intergrity,
// Delete if this Machine is not referenced by other resources in the datastore.
// If there are any references, delete will be rejected and an error message will be thrown.
func DeleteMachine(ctx context.Context, id string) error {
	err := ValidateDeleteMachine(ctx, id)
	if err != nil {
		return err
	}
	return registration.DeleteMachine(ctx, id)
}

// ImportMachines creates or updates a batch of machines in datastore
func ImportMachines(ctx context.Context, machines []*fleet.Machine) (*fleetds.OpResults, error) {
	return registration.ImportMachines(ctx, machines)
}
