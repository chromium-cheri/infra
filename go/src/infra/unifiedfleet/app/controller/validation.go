// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"
	"strings"

	"go.chromium.org/luci/common/logging"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fleet "infra/unifiedfleet/api/v1/proto"
	"infra/unifiedfleet/app/model/configuration"
	fleetds "infra/unifiedfleet/app/model/datastore"
	"infra/unifiedfleet/app/model/inventory"
	"infra/unifiedfleet/app/model/registration"
)

var (
	errorMessage string = "There is no %s with %sID %s in the system.\n"
)

// Resource contains the fleet entity to be checked and the ID and Kind
type Resource struct {
	Kind   string
	ID     string
	Entity fleetds.FleetEntity
}

// ValidateMachine validates if a machine can be created/updated in the datastore.
func ValidateMachine(ctx context.Context, machine *fleet.Machine) error {
	var NotFound bool = false
	var resources []Resource
	var errorMsg strings.Builder
	errorMsg.WriteString(fmt.Sprintf("Cannot create Machine %s:\n", machine.Name))

	kvmID := machine.GetChromeBrowserMachine().GetKvmInterface().GetKvm()
	rpmID := machine.GetChromeBrowserMachine().GetRpmInterface().GetRpm()
	switchID := machine.GetChromeBrowserMachine().GetNetworkDeviceInterface().GetSwitch()
	nicID := machine.GetChromeBrowserMachine().GetNic()
	dracID := machine.GetChromeBrowserMachine().GetDrac()
	chromePlatformID := machine.GetChromeBrowserMachine().GetChromePlatform()
	if kvmID != "" {
		resources = append(resources, getKVMResource(kvmID))
	}
	if rpmID != "" {
		resources = append(resources, getRPMResource(rpmID))
	}
	if switchID != "" {
		resources = append(resources, getSwitchResource(switchID))
	}
	if nicID != "" {
		resources = append(resources, getNicResource(nicID))
	}
	if dracID != "" {
		resources = append(resources, getDracResource(dracID))
	}
	if chromePlatformID != "" {
		resources = append(resources, getChromePlatformResource(chromePlatformID))
	}

	if len(resources) == 0 {
		return nil
	}
	checkEntities := make([]fleetds.FleetEntity, 0, len(resources))
	for _, resource := range resources {
		checkEntities = append(checkEntities, resource.Entity)
	}
	exists, err := fleetds.Exists(ctx, checkEntities)
	if err == nil {
		for i := range checkEntities {
			if !exists[i] {
				NotFound = true
				errorMsg.WriteString(fmt.Sprintf(errorMessage, resources[i].Kind, resources[i].Kind, resources[i].ID))
			}
		}
	}
	if NotFound {
		logging.Errorf(ctx, errorMsg.String())
		return status.Errorf(codes.FailedPrecondition, errorMsg.String())
	}
	return nil
}

//ValidateDeleteMachine validates if a Machine can be deleted
func ValidateDeleteMachine(ctx context.Context, id string) error {
	machinelses, err := inventory.QueryMachineLSEByPropertyName(ctx, "machine_ids", id, true)
	if err != nil {
		return err
	}
	if len(machinelses) > 0 {
		var errorMsg strings.Builder
		errorMsg.WriteString(fmt.Sprintf("Machine %s cannot be deleted because there are other resources which are referring this Machine.", id))
		errorMsg.WriteString(fmt.Sprintf("\nMachineLSEs referring the Machine:\n"))
		for _, machinelse := range machinelses {
			errorMsg.WriteString(machinelse.Name + ", ")
		}
		logging.Errorf(ctx, errorMsg.String())
		return status.Errorf(codes.FailedPrecondition, errorMsg.String())
	}
	return nil
}

func getChromePlatformResource(chromePlatformID string) Resource {
	return Resource{
		Kind: configuration.ChromePlatformKind,
		ID:   chromePlatformID,
		Entity: &configuration.ChromePlatformEntity{
			ID: chromePlatformID,
		},
	}
}

func getMachineLSEProtoTypeResource(machineLSEProtoTypeID string) Resource {
	return Resource{
		Kind: configuration.MachineLSEPrototypeKind,
		ID:   machineLSEProtoTypeID,
		Entity: &configuration.MachineLSEPrototypeEntity{
			ID: machineLSEProtoTypeID,
		},
	}
}

func getRackLSEProtoTypeResource(rackLSEProtoTypeID string) Resource {
	return Resource{
		Kind: configuration.RackLSEPrototypeKind,
		ID:   rackLSEProtoTypeID,
		Entity: &configuration.RackLSEPrototypeEntity{
			ID: rackLSEProtoTypeID,
		},
	}
}

func getMachineResource(machineID string) Resource {
	return Resource{
		Kind: registration.MachineKind,
		ID:   machineID,
		Entity: &registration.MachineEntity{
			ID: machineID,
		},
	}
}

func getRackResource(rackID string) Resource {
	return Resource{
		Kind: registration.RackKind,
		ID:   rackID,
		Entity: &registration.RackEntity{
			ID: rackID,
		},
	}
}

func getKVMResource(kvmID string) Resource {
	return Resource{
		Kind: registration.KVMKind,
		ID:   kvmID,
		Entity: &registration.KVMEntity{
			ID: kvmID,
		},
	}
}

func getRPMResource(rpmID string) Resource {
	return Resource{
		Kind: registration.RPMKind,
		ID:   rpmID,
		Entity: &registration.RPMEntity{
			ID: rpmID,
		},
	}
}

func getSwitchResource(switchID string) Resource {
	return Resource{
		Kind: registration.SwitchKind,
		ID:   switchID,
		Entity: &registration.SwitchEntity{
			ID: switchID,
		},
	}
}

func getNicResource(nicID string) Resource {
	return Resource{
		Kind: registration.NicKind,
		ID:   nicID,
		Entity: &registration.NicEntity{
			ID: nicID,
		},
	}
}

func getDracResource(dracID string) Resource {
	return Resource{
		Kind: registration.DracKind,
		ID:   dracID,
		Entity: &registration.DracEntity{
			ID: dracID,
		},
	}
}

func getVlanResource(vlanID string) Resource {
	return Resource{
		Kind: registration.VlanKind,
		ID:   vlanID,
		Entity: &registration.VlanEntity{
			ID: vlanID,
		},
	}
}
