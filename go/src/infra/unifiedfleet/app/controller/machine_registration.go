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

	ufspb "infra/unifiedfleet/api/v1/proto"
	"infra/unifiedfleet/app/model/registration"
)

// MachineRegistration creates a new machine, new nic and a new drac in datastore.
func MachineRegistration(ctx context.Context, machine *ufspb.Machine, nics []*ufspb.Nic, drac *ufspb.Drac) (*ufspb.Machine, []*ufspb.Nic, *ufspb.Drac, error) {
	f := func(ctx context.Context) error {
		// 1. Check if machine/nic/drac already exists
		err := validateMachineRegistration(ctx, machine, nics, drac)
		if err != nil {
			return err
		}

		// 2. Check if machine is valid
		err = ValidateMachine(ctx, machine)
		if err != nil {
			return err
		}

		// 2. Validate and create nic
		if nics != nil {
			var n []string = make([]string, 0, len(nics))
			for _, nic := range nics {
				err = ValidateNic(ctx, nic)
				if err != nil {
					return err
				}
				n = append(n, nic.Name)
			}
			nics, err = registration.BatchUpdateNics(ctx, nics)
			if err != nil {
				return err
			}
			// This is output only field. Overwrite the input value.
			if machine.GetChromeBrowserMachine() != nil {
				machine.GetChromeBrowserMachine().Nics = n
			}
		}

		// 3. Validate and create drac
		if drac != nil {
			err = ValidateDrac(ctx, drac)
			if err != nil {
				return err
			}
			dracs, err := registration.BatchUpdateDracs(ctx, []*ufspb.Drac{drac})
			if err != nil {
				return err
			}
			if len(dracs) > 0 {
				drac = dracs[0]
			} else {
				drac = nil
			}
			// This is output only field. Overwrite the input value.
			if machine.GetChromeBrowserMachine() != nil {
				machine.GetChromeBrowserMachine().Drac = drac.Name
			}
		}

		// 4. Create machine
		machines, err := registration.BatchUpdateMachines(ctx, []*ufspb.Machine{machine})
		if err != nil {
			return err
		}
		if len(machines) > 0 {
			machine = machines[0]
		} else {
			machine = nil
		}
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

	return ResourceAlreadyExists(ctx, resources, &errorMsg)
}
