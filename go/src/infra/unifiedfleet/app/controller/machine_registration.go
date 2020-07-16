// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"
	"strings"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ufspb "infra/unifiedfleet/api/v1/proto"
	"infra/unifiedfleet/app/model/registration"
	ufsUtil "infra/unifiedfleet/app/util"
)

// MachineRegistration creates a new machine, new nic and a new drac in datastore.
func MachineRegistration(ctx context.Context, machine *ufspb.Machine, nics []*ufspb.Nic, drac *ufspb.Drac) (*ufspb.Machine, []*ufspb.Nic, *ufspb.Drac, error) {
	f := func(ctx context.Context) error {
		// 1. Check if machine/nic/drac already exists
		resources := []*Resource{GetMachineResource(machine.Name)}
		for _, nic := range nics {
			resources = append(resources, GetNicResource(nic.Name))
		}
		if drac != nil {
			resources = append(resources, GetDracResource(drac.Name))
		}
		err := resourceAlreadyExists(ctx, resources, nil)
		if err != nil {
			return err
		}

		// 2. Validate and create nic
		if nics != nil {
			if machine.GetChromeBrowserMachine() == nil {
				errorMsg := fmt.Sprintf("Machine %s is not a browser machine."+
					"Nics can only be added to a browser machine.", machine.Name)
				return status.Errorf(codes.FailedPrecondition, errorMsg)
			}
			var n []string = make([]string, 0, len(nics))
			for _, nic := range nics {
				// Change nic name format
				nic.Name = ufsUtil.GetNicName(machine.Name, nic.Name)
				err = validateNicReferences(ctx, nic)
				if err != nil {
					return err
				}
				n = append(n, nic.Name)
			}
			// we use this func as it is a non-atomic operation and can be used to
			// run within a transaction to make it atomic. Datastore doesnt allow
			// nested transactions.
			nics, err = registration.BatchUpdateNics(ctx, nics)
			if err != nil {
				return err
			}
			// This is output only field. Overwrite the input value.
			machine.GetChromeBrowserMachine().Nics = n
		}

		// 3. Validate and create drac
		if drac != nil {
			if machine.GetChromeBrowserMachine() == nil {
				errorMsg := fmt.Sprintf("Machine %s is not a browser machine."+
					"Drac can only be added to a browser machine.", machine.Name)
				return status.Errorf(codes.FailedPrecondition, errorMsg)
			}
			err = validateDracReferences(ctx, drac)
			if err != nil {
				return err
			}
			// we use this func as it is a non-atomic operation and can be used to
			// run within a transaction to make it atomic. Datastore doesnt allow
			// nested transactions.
			dracs, err := registration.BatchUpdateDracs(ctx, []*ufspb.Drac{drac})
			if err != nil {
				return err
			}
			drac = dracs[0]
			// This is output only field. Overwrite the input value.
			machine.GetChromeBrowserMachine().Drac = drac.Name
		}

		// 4. Validate machine for referenced resources
		err = validateMachineReferences(ctx, machine)
		if err != nil {
			return err
		}

		// 5. Create machine
		// we use this func as it is a non-atomic operation and can be used to
		// run within a transaction to make it atomic. Datastore doesnt allow
		// nested transactions.
		machines, err := registration.BatchUpdateMachines(ctx, []*ufspb.Machine{machine})
		if err != nil {
			return err
		}
		machine = machines[0]
		return nil
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to register machine: %s", err)
		return nil, nil, nil, err
	}
	return machine, nics, drac, nil
}

// validateMachineRegistration validates if a machine, nic and drac can be created in the datastore.
//
// Checks if the resources already exists in the system.
func validateMachineRegistration(ctx context.Context, machine *ufspb.Machine, nics []*ufspb.Nic, drac *ufspb.Drac) error {
	var resources []*Resource
	var errorMsg strings.Builder
	errorMsg.WriteString(fmt.Sprintf("Cannot register machine %s:\n", machine.Name))

	if machine != nil {
		resources = append(resources, GetMachineResource(machine.Name))
	}
	for _, nic := range nics {
		resources = append(resources, GetNicResource(nic.Name))
	}
	if drac != nil {
		resources = append(resources, GetDracResource(drac.Name))
	}

	return resourceAlreadyExists(ctx, resources, &errorMsg)
}
