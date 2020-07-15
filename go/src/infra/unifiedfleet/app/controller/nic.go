// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"
	"strings"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ufspb "infra/unifiedfleet/api/v1/proto"
	ufsds "infra/unifiedfleet/app/model/datastore"
	"infra/unifiedfleet/app/model/registration"
	ufsUtil "infra/unifiedfleet/app/util"
)

// CreateNic creates a new nic in datastore.
//
// Checks if the resources referenced by the Nic input already exists
// in the system before creating a new Nic
func CreateNic(ctx context.Context, nic *ufspb.Nic, machineName string) (*ufspb.Nic, error) {
	f := func(ctx context.Context) error {
		// 1. Check if Nic already exists
		entity := &registration.NicEntity{
			ID: nic.Name,
		}
		existsResults, err := datastore.Exists(ctx, entity)
		if err == nil {
			if existsResults.All() {
				errorMsg := fmt.Sprintf("Nic %s already exists in the system.\n", nic.Name)
				return status.Errorf(codes.AlreadyExists, errorMsg)
			}
		} else {
			logging.Errorf(ctx, "Failed to check existence: %s", err)
			return status.Errorf(codes.Internal, ufsds.InternalError)
		}

		// 2. Validate if given switch exists in the system
		err = validateNic(ctx, nic)
		if err != nil {
			return err
		}

		// 3. Update the machine with new nic information
		err = addNicToMachine(ctx, machineName, nic.Name)
		if err != nil {
			return err
		}

		// 4. Create a nic entry
		_, err = registration.BatchUpdateNics(ctx, []*ufspb.Nic{nic})
		if err != nil {
			return errors.Annotate(err, "Unable to create nic %s", nic.Name).Err()
		}
		return nil
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to create entity in datastore: %s", err)
		return nil, err
	}
	return nic, nil
}

// UpdateNic updates nic in datastore.
//
// Checks if the resources referenced by the Nic input already exists
// in the system before updating a Nic
func UpdateNic(ctx context.Context, nic *ufspb.Nic, machineName string) (*ufspb.Nic, error) {
	f := func(ctx context.Context) error {
		// 1. Check if nic is not found
		entity := &registration.NicEntity{
			ID: nic.Name,
		}
		existsResults, err := datastore.Exists(ctx, entity)
		if err == nil {
			if !existsResults.All() {
				errorMsg := fmt.Sprintf("Nic %s does not exist in the system.\n", nic.Name)
				return status.Errorf(codes.NotFound, errorMsg)
			}
		} else {
			logging.Errorf(ctx, "Failed to check existence: %s", err)
			return status.Errorf(codes.Internal, ufsds.InternalError)
		}

		// 2. Validate if given switch exists in the system
		err = validateNic(ctx, nic)
		if err != nil {
			return err
		}

		// 3. Get the old machine associated with nic
		oldMachine, err := getMachineForNic(ctx, nic.Name)
		if err != nil {
			return err
		}

		// User is trying to associate this nic with a different machine.
		if !strings.EqualFold(oldMachine.Name, machineName) {
			// 4. Remove the association between old Machine and this nic.
			err := removeNicFromMachines(ctx, []*ufspb.Machine{oldMachine}, nic.Name)
			if err != nil {
				return err
			}

			// 5. validate and update the machine with new nic information
			err = addNicToMachine(ctx, machineName, nic.Name)
			if err != nil {
				return err
			}
		}

		// 6. Update nic entry
		_, err = registration.BatchUpdateNics(ctx, []*ufspb.Nic{nic})
		if err != nil {
			return errors.Annotate(err, "Unable to create nic %s", nic.Name).Err()
		}
		return nil
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to create entity in datastore: %s", err)
		return nil, err
	}
	return nic, nil
}

// getMachineForNic return machine associated with the nic.
func getMachineForNic(ctx context.Context, id string) (*ufspb.Machine, error) {
	machines, err := registration.QueryMachineByPropertyName(ctx, "nic_ids", id, false)
	if err != nil {
		return nil, errors.Annotate(err, "Unable to query machine for nic %s", id).Err()
	}
	if machines == nil || len(machines) == 0 {
		errorMsg := fmt.Sprintf("No machine associated with the nic %s. Data discrepancy error.\n", id)
		return nil, status.Errorf(codes.Internal, errorMsg)
	}
	if len(machines) > 1 {
		errorMsg := fmt.Sprintf("More than one machine associated the nic %s. Data discrepancy error.\n", id)
		return nil, status.Errorf(codes.Internal, errorMsg)
	}
	return machines[0], nil
}

// removeNicFromMachines removes the nic info from machines and updates the machines in datastore.
func removeNicFromMachines(ctx context.Context, machines []*ufspb.Machine, id string) error {
	for _, machine := range machines {
		nics := machine.GetChromeBrowserMachine().GetNics()
		nics = ufsUtil.RemoveStringEntry(nics, id)
		machine.GetChromeBrowserMachine().Nics = nics
	}
	_, err := registration.BatchUpdateMachines(ctx, machines)
	if err != nil {
		return errors.Annotate(err, "Unable to remove nic information %s from machine", id).Err()
	}
	return nil
}

// addNicToMachine adds the nic info to the machine and updates the machine in datastore.
func addNicToMachine(ctx context.Context, machineName, nicName string) error {
	machine, err := registration.GetMachine(ctx, machineName)
	if err != nil {
		return errors.Annotate(err, "Unable to get machine %s for nic %s", machineName, nicName).Err()
	}
	if machine == nil {
		errorMsg := fmt.Sprintf("Machine %s does not exist in the system. "+
			"Please register the machine or give a valid machine name.", machineName)
		return status.Errorf(codes.FailedPrecondition, errorMsg)
	}
	// Update machine with nic info only for browser machine
	if machine.GetChromeBrowserMachine() != nil {
		var nics []string
		if machine.GetChromeBrowserMachine().GetNics() != nil {
			nics = machine.GetChromeBrowserMachine().GetNics()
			nics = append(nics, nicName)
		} else {
			nics = []string{nicName}
		}
		machine.GetChromeBrowserMachine().Nics = nics

		_, err := registration.BatchUpdateMachines(ctx, []*ufspb.Machine{machine})
		if err != nil {
			return errors.Annotate(err, "Unable to update machine %s with nic %s information", machineName, nicName).Err()
		}
	}
	return nil
}

// GetNic returns nic for the given id from datastore.
func GetNic(ctx context.Context, id string) (*ufspb.Nic, error) {
	return registration.GetNic(ctx, id)
}

// ListNics lists the nics
func ListNics(ctx context.Context, pageSize int32, pageToken string) ([]*ufspb.Nic, string, error) {
	return registration.ListNics(ctx, pageSize, pageToken)
}

// DeleteNic deletes the nic in datastore
//
// For referential data intergrity,
// 1. Delete the nic
// 3. Get the machine associated with this nic
// 2. Update the machine by removing the association with this nic
func DeleteNic(ctx context.Context, id string) error {
	f := func(ctx context.Context) error {
		// 1. Delete the nic
		err := registration.DeleteNic(ctx, id)
		if err != nil {
			return errors.Annotate(err, "nic %s not found", id).Err()
		}

		// 2. Get the machine associated with nic
		machines, err := registration.QueryMachineByPropertyName(ctx, "nic_ids", id, false)
		if err != nil {
			return errors.Annotate(err, "Unable to query machine for nic %s", id).Err()
		}
		if machines == nil || len(machines) == 0 {
			logging.Warningf(ctx, "No machine associated with the nic %s. Data discrepancy error.\n", id)
			return nil
		}
		if len(machines) > 1 {
			logging.Warningf(ctx, "More than one machine associated the nic %s. Data discrepancy error.\n", id)
		}

		// 3. Remove the association between the machine and this nic.
		err = removeNicFromMachines(ctx, machines, id)
		if err != nil {
			return err
		}

		return nil
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to delete entity in datastore: %s", err)
		return err
	}
	return nil
}

// ImportNics creates or updates a batch of nics in datastore
func ImportNics(ctx context.Context, nics []*ufspb.Nic) (*ufsds.OpResults, error) {
	return registration.ImportNics(ctx, nics)
}

// ReplaceNic replaces an old Nic with new Nic in datastore
//
// It does a delete of old nic and create of new Nic.
// All the steps are in done in a transaction to preserve consistency on failure.
// Before deleting the old Nic, it will get all the resources referencing
// the old Nic. It will update all the resources which were referencing
// the old Nic(got in the last step) with new Nic.
// Deletes the old Nic.
// Creates the new Nic.
// This will preserve data integrity in the system.
func ReplaceNic(ctx context.Context, oldNic *ufspb.Nic, newNic *ufspb.Nic) (*ufspb.Nic, error) {
	// TODO(eshwarn) : implement replace after user testing the tool
	return nil, nil
}

// validateNic validates if a nic can be created/updated in the datastore.
//
// Checks if the resources referenced by the given Nic input already exists
// in the system. Returns an error if any resource referenced by the Nic input
// does not exist in the system.
func validateNic(ctx context.Context, nic *ufspb.Nic) error {
	var resources []*Resource
	var errorMsg strings.Builder
	errorMsg.WriteString(fmt.Sprintf("Cannot create Nic %s:\n", nic.Name))

	switchID := nic.GetSwitchInterface().GetSwitch()
	if switchID != "" {
		resources = append(resources, GetSwitchResource(switchID))
	}

	return ResourceExist(ctx, resources, &errorMsg)
}
