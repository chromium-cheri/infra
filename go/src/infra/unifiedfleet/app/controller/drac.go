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
)

// CreateDrac creates a new drac in datastore.
//
// Checks if the resources referenced by the Drac input already exists
// in the system before creating a new Drac
func CreateDrac(ctx context.Context, drac *ufspb.Drac, machineName string) (*ufspb.Drac, error) {
	f := func(ctx context.Context) error {
		// 1. Check if drac already exists
		entity := &registration.DracEntity{
			ID: drac.Name,
		}
		existsResults, err := datastore.Exists(ctx, entity)
		if err == nil {
			if existsResults.All() {
				errorMsg := fmt.Sprintf("Drac %s already exists in the system.\n", drac.Name)
				return status.Errorf(codes.AlreadyExists, errorMsg)
			}
		} else {
			logging.Errorf(ctx, "Failed to check existence: %s", err)
			return status.Errorf(codes.Internal, ufsds.InternalError)
		}

		// 2. Validate if given switch exists in the system
		err = ValidateDrac(ctx, drac)
		if err != nil {
			return err
		}

		// 3. Update the machine with new drac information
		err = addDracToMachine(ctx, machineName, drac.Name)
		if err != nil {
			return err
		}

		// 4. Create a drac entry
		_, err = registration.BatchUpdateDracs(ctx, []*ufspb.Drac{drac})
		if err != nil {
			return errors.Annotate(err, "Unable to create drac %s", drac.Name).Err()
		}
		return nil
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to create drac in datastore: %s", err)
		return nil, err
	}
	return drac, nil
}

// UpdateDrac updates drac in datastore.
//
// Checks if the resources referenced by the Drac input already exists
// in the system before updating a Drac
func UpdateDrac(ctx context.Context, drac *ufspb.Drac, machineName string) (*ufspb.Drac, error) {
	f := func(ctx context.Context) error {
		// 1. Check if drac is not found
		entity := &registration.DracEntity{
			ID: drac.Name,
		}
		existsResults, err := datastore.Exists(ctx, entity)
		if err == nil {
			if !existsResults.All() {
				errorMsg := fmt.Sprintf("Drac %s does not exist in the system.\n", drac.Name)
				return status.Errorf(codes.NotFound, errorMsg)
			}
		} else {
			logging.Errorf(ctx, "Failed to check existence: %s", err)
			return status.Errorf(codes.Internal, ufsds.InternalError)
		}

		// 2. Validate if given switch exists in the system
		err = ValidateDrac(ctx, drac)
		if err != nil {
			return err
		}

		// 3. Get the old machine associated with drac
		oldMachine, err := getMachineForDrac(ctx, drac.Name)
		if err != nil {
			return err
		}

		// User is trying to associate this drac with a different machine.
		if !strings.EqualFold(oldMachine.Name, machineName) {
			// 4. Remove the association between old Machine and this drac.
			err := removeDracFromMachines(ctx, []*ufspb.Machine{oldMachine})
			if err != nil {
				return err
			}

			// 5. validate and update the machine with new drac information
			err = addDracToMachine(ctx, machineName, drac.Name)
			if err != nil {
				return err
			}
		}

		// 6. Update drac entry
		_, err = registration.BatchUpdateDracs(ctx, []*ufspb.Drac{drac})
		if err != nil {
			return errors.Annotate(err, "Unable to create drac %s", drac.Name).Err()
		}
		return nil
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to create drac in datastore: %s", err)
		return nil, err
	}
	return drac, nil
}

// GetDrac returns drac for the given id from datastore.
func GetDrac(ctx context.Context, id string) (*ufspb.Drac, error) {
	return registration.GetDrac(ctx, id)
}

// ListDracs lists the dracs
func ListDracs(ctx context.Context, pageSize int32, pageToken string) ([]*ufspb.Drac, string, error) {
	return registration.ListDracs(ctx, pageSize, pageToken)
}

// DeleteDrac deletes the drac in datastore
//
// For referential data intergrity,
// 1. Delete the drac
// 3. Get the machine associated with this drac
// 2. Update the machine by removing the association with this drac
func DeleteDrac(ctx context.Context, id string) error {
	f := func(ctx context.Context) error {
		// 1. Delete the drac
		err := registration.DeleteDrac(ctx, id)
		if err != nil {
			return err
		}

		// 2. Get the machine associated with drac
		machines, err := registration.QueryMachineByPropertyName(ctx, "drac_id", id, false)
		if err != nil {
			return errors.Annotate(err, "Unable to query machine for drac %s", id).Err()
		}
		if machines == nil || len(machines) == 0 {
			logging.Warningf(ctx, "No machine associated with the drac %s. Data discrepancy error.\n", id)
			return nil
		}
		if len(machines) > 1 {
			logging.Warningf(ctx, "More than one machine associated the drac %s. Data discrepancy error.\n", id)
		}

		// 3. Remove the association between the machine and this drac.
		err = removeDracFromMachines(ctx, machines)
		if err != nil {
			return err
		}

		return nil
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to delete drac in datastore: %s", err)
		return err
	}
	return nil
}

// ImportDracs creates or updates a batch of dracs in datastore
func ImportDracs(ctx context.Context, dracs []*ufspb.Drac) (*ufsds.OpResults, error) {
	return registration.ImportDracs(ctx, dracs)
}

// ReplaceDrac replaces an old Drac with new Drac in datastore
//
// It does a delete of old drac and create of new Drac.
// All the steps are in done in a transaction to preserve consistency on failure.
// Before deleting the old Drac, it will get all the resources referencing
// the old Drac. It will update all the resources which were referencing
// the old Drac(got in the last step) with new Drac.
// Deletes the old Drac.
// Creates the new Drac.
// This will preserve data integrity in the system.
func ReplaceDrac(ctx context.Context, oldDrac *ufspb.Drac, newDrac *ufspb.Drac) (*ufspb.Drac, error) {
	// TODO(eshwarn) : implement replace after user testing the tool
	return nil, nil
}

// ValidateDrac validates if a drac can be created/updated in the datastore.
//
// Checks if the resources referenced by the given Drac input already exists
// in the system. Returns an error if any resource referenced by the Drac input
// does not exist in the system.
func ValidateDrac(ctx context.Context, drac *ufspb.Drac) error {
	var resources []*Resource
	var errorMsg strings.Builder
	errorMsg.WriteString(fmt.Sprintf("Cannot create Drac %s:\n", drac.Name))

	switchID := drac.GetSwitchInterface().GetSwitch()
	if switchID != "" {
		resources = append(resources, GetSwitchResource(switchID))
	}

	return ResourceExist(ctx, resources, &errorMsg)
}

// validateDeleteDrac validates if a Drac can be deleted
//
// Checks if this Drac(DracID) is not referenced by other resources in the datastore.
// If there are any other references, delete will be rejected and an error will be returned.
func validateDeleteDrac(ctx context.Context, id string) error {
	machines, err := registration.QueryMachineByPropertyName(ctx, "drac_id", id, true)
	if err != nil {
		return err
	}
	if len(machines) > 0 {
		var errorMsg strings.Builder
		errorMsg.WriteString(fmt.Sprintf("Drac %s cannot be deleted because there are other resources which are referring this Drac.", id))
		errorMsg.WriteString(fmt.Sprintf("\nMachines referring the Drac:\n"))
		for _, machine := range machines {
			errorMsg.WriteString(machine.Name + ", ")
		}
		logging.Errorf(ctx, errorMsg.String())
		return status.Errorf(codes.FailedPrecondition, errorMsg.String())
	}
	return nil
}

// getMachineForDrac return machine associated with the drac.
func getMachineForDrac(ctx context.Context, id string) (*ufspb.Machine, error) {
	machines, err := registration.QueryMachineByPropertyName(ctx, "drac_id", id, false)
	if err != nil {
		return nil, errors.Annotate(err, "Unable to query machine for drac %s", id).Err()
	}
	if machines == nil || len(machines) == 0 {
		errorMsg := fmt.Sprintf("No machine associated with the drac %s. Data discrepancy error.\n", id)
		return nil, status.Errorf(codes.Internal, errorMsg)
	}
	if len(machines) > 1 {
		errorMsg := fmt.Sprintf("More than one machine associated the drac %s. Data discrepancy error.\n", id)
		return nil, status.Errorf(codes.Internal, errorMsg)
	}
	return machines[0], nil
}

// removeDracFromMachines removes the drac info from machines and updates the machines in datastore.
func removeDracFromMachines(ctx context.Context, machines []*ufspb.Machine) error {
	for _, machine := range machines {
		machine.GetChromeBrowserMachine().Drac = ""
	}
	_, err := registration.BatchUpdateMachines(ctx, machines)
	if err != nil {
		return errors.Annotate(err, "Unable to remove drac information from machine").Err()
	}
	return nil
}

// addDracToMachine adds the drac info to the machine and updates the machine in datastore.
func addDracToMachine(ctx context.Context, machineName, dracName string) error {
	machine, err := registration.GetMachine(ctx, machineName)
	if err != nil {
		return errors.Annotate(err, "Unable to get machine %s for drac %s", machineName, dracName).Err()
	}
	if machine == nil {
		errorMsg := fmt.Sprintf("Machine %s does not exist in the system. "+
			"Please register the machine or give a valid machine name.", machineName)
		return status.Errorf(codes.FailedPrecondition, errorMsg)
	}
	// Update machine with drac info only for browser machine
	if machine.GetChromeBrowserMachine() != nil {
		machine.GetChromeBrowserMachine().Drac = dracName
		_, err := registration.BatchUpdateMachines(ctx, []*ufspb.Machine{machine})
		if err != nil {
			return errors.Annotate(err, "Unable to update machine %s with drac %s information", machineName, dracName).Err()
		}
	}
	return nil
}
