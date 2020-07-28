// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	crimson "go.chromium.org/luci/machine-db/api/crimson/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ufspb "infra/unifiedfleet/api/v1/proto"
	"infra/unifiedfleet/app/model/configuration"
	ufsds "infra/unifiedfleet/app/model/datastore"
	"infra/unifiedfleet/app/model/inventory"
	"infra/unifiedfleet/app/model/registration"
	ufsUtil "infra/unifiedfleet/app/util"
)

// CreateNic creates a new nic in datastore.
//
// Checks if the resources referenced by the Nic input already exists
// in the system before creating a new Nic
func CreateNic(ctx context.Context, nic *ufspb.Nic, machineName string) (*ufspb.Nic, error) {
	changes := LogNicChanges(nil, nic)
	f := func(ctx context.Context) error {
		// 1. Validate the input
		if err := validateCreateNic(ctx, nic, machineName); err != nil {
			return err
		}

		// 2. Get browser machine to associate the nic
		machine, err := getBrowserMachine(ctx, machineName)
		if err != nil {
			return err
		}

		// 3. Update the browser machine with new nic information
		if cs, err := addNicToBrowserMachine(ctx, machine, nic.Name); err == nil {
			changes = append(changes, cs...)
		} else {
			return err
		}

		// 4. Create a nic entry
		// we use this func as it is a non-atomic operation and can be used to
		// run within a transaction to make it atomic. Datastore doesnt allow
		// nested transactions.
		if _, err = registration.BatchUpdateNics(ctx, []*ufspb.Nic{nic}); err != nil {
			return errors.Annotate(err, "Unable to create nic %s", nic.Name).Err()
		}
		return nil
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to create entity in datastore: %s", err)
		return nil, err
	}

	// Log the changes
	SaveChangeEvents(ctx, changes)
	return nic, nil
}

// UpdateNic updates nic in datastore.
//
// Checks if the resources referenced by the Nic input already exists
// in the system before updating a Nic
func UpdateNic(ctx context.Context, nic *ufspb.Nic, machineName string) (*ufspb.Nic, error) {
	changes := make([]*ufspb.ChangeEvent, 0)
	f := func(ctx context.Context) error {
		// 1. Validate the input
		if err := validateUpdateNic(ctx, nic, machineName); err != nil {
			return err
		}

		oldNic, _ := registration.GetNic(ctx, nic.GetName())
		changes = append(changes, LogNicChanges(oldNic, nic)...)
		if machineName != "" {
			// 2. Get the old browser machine associated with nic
			oldMachine, err := getBrowserMachineForNic(ctx, nic.Name)
			if err != nil {
				return err
			}

			// User is trying to associate this nic with a different browser machine.
			if oldMachine.Name != machineName {
				// 3. Get browser machine to associate the nic
				machine, err := getBrowserMachine(ctx, machineName)
				if err != nil {
					return err
				}

				// 4. Remove the association between old browser machine and this nic.
				if cs, err := removeNicFromBrowserMachines(ctx, []*ufspb.Machine{oldMachine}, nic.Name); err == nil {
					changes = append(changes, cs...)
				} else {
					return err
				}

				// 5. Update the browser machine with new nic information
				if cs, err := addNicToBrowserMachine(ctx, machine, nic.Name); err == nil {
					changes = append(changes, cs...)
				} else {
					return err
				}
			}
		}

		// 6. Update nic entry
		// we use this func as it is a non-atomic operation and can be used to
		// run within a transaction. Datastore doesnt allow nested transactions.
		if _, err := registration.BatchUpdateNics(ctx, []*ufspb.Nic{nic}); err != nil {
			return errors.Annotate(err, "Unable to create nic %s", nic.Name).Err()
		}
		return nil
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to create entity in datastore: %s", err)
		return nil, err
	}
	// Log the changes
	SaveChangeEvents(ctx, changes)
	return nic, nil
}

func deleteHostHelper(ctx context.Context, dhcp *ufspb.DHCPConfig) error {
	logging.Debugf(ctx, "Found existing dhcp configs for host %s", dhcp.GetHostname())
	logging.Debugf(ctx, "Deleting dhcp %s (%s)", dhcp.GetHostname(), dhcp.GetIp())
	if err := configuration.DeleteDHCP(ctx, dhcp.GetHostname()); err != nil {
		return errors.Annotate(err, fmt.Sprintf("Fail to delete dhcp: hostname %q, ip %q", dhcp.GetHostname(), dhcp.GetIp())).Err()
	}
	ips, err := configuration.QueryIPByPropertyName(ctx, map[string]string{"ipv4_str": dhcp.GetIp()})
	if err != nil {
		return errors.Annotate(err, fmt.Sprintf("Fail to query ip by ipv4 str: %q", dhcp.GetIp())).Err()
	}
	if ips == nil {
		return nil
	}
	ips[0].Occupied = false
	logging.Debugf(ctx, "Update ip %s to non-occupied", ips[0].GetIpv4Str())
	if _, err := configuration.BatchUpdateIPs(ctx, ips); err != nil {
		return errors.Annotate(err, fmt.Sprintf("Fail to update ip: %q (ipv4: %q, vlan %q)", ips[0].GetId(), ips[0].GetIpv4Str(), ips[0].GetVlan())).Err()
	}
	return nil
}

// UpdateNicHost updates the nic host in datastore.
func UpdateNicHost(ctx context.Context, nic *ufspb.Nic, vlanName string) (*ufspb.Nic, error) {
	f := func(ctx context.Context) error {
		// 1. Validate the input
		if err := validateUpdateNicHost(ctx, nic, vlanName); err != nil {
			return err
		}

		// 1. Get the corresponding machine and host of this nic.
		machine, err := getBrowserMachineForNic(ctx, nic.Name)
		if err != nil {
			return err
		}
		machinelses, err := inventory.QueryMachineLSEByPropertyName(ctx, "machine_ids", machine.Name, false)
		if err != nil {
			return errors.Annotate(err, "Fail to get the host of the machine that this nic is attached to").Err()
		}
		machinelse := machinelses[0]

		// 3. Verify if the hostname is already set with IP. if yes, remove the current binding.
		dhcp, err := configuration.GetDHCPConfig(ctx, machinelse.GetHostname())
		s, ok := status.FromError(err)
		if ok && s.Code() == codes.Internal {
			return errors.Annotate(err, "Fail to query dhcpHost").Err()
		}
		if err == nil {
			if err := deleteHostHelper(ctx, dhcp); err != nil {
				return err
			}
		}

		// 4. Set IP and DHCP configs
		ips, err := getFreeIP(ctx, vlanName, 1)
		if err != nil {
			return errors.Annotate(err, "Failed to find new IP to for nic %s", nic.Name).Err()
		}
		if ips[0].GetIpv4Str() == "" {
			return errors.New(fmt.Sprintf("No empty ip is found. Found ip: %q, vlan %q", ips[0].GetId(), ips[0].GetVlan()))
		}
		logging.Debugf(ctx, "Get free ip %s", ips[0].GetIpv4Str())
		ips[0].Occupied = true
		if _, err := configuration.BatchUpdateIPs(ctx, ips); err != nil {
			return errors.Annotate(err, "Failed to update IP %s (%s)", ips[0].GetId(), ips[0].GetIpv4Str()).Err()
		}
		if _, err := configuration.BatchUpdateDHCPs(ctx, []*ufspb.DHCPConfig{
			{
				Hostname:   machinelse.GetHostname(),
				Ip:         ips[0].GetIpv4Str(),
				MacAddress: nic.GetMacAddress(),
			},
		}); err != nil {
			return errors.Annotate(err, "Failed to update dhcp configs for host %s and mac address %s", machinelse.GetHostname(), nic.GetMacAddress()).Err()
		}
		machinelse.Nic = nic.Name
		if _, err := inventory.BatchUpdateMachineLSEs(ctx, []*ufspb.MachineLSE{machinelse}); err != nil {
			return errors.Annotate(err, "Failed to update the correlated nic name to machine lse").Err()
		}
		return nil
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to assign IP to the nic: %s", err)
		return nil, err
	}
	return nic, nil
}

// DeleteNicHost updates the nic host in datastore.
func DeleteNicHost(ctx context.Context, nic *ufspb.Nic) (*ufspb.Nic, error) {
	f := func(ctx context.Context) error {
		// 1. Get the corresponding machine of this nic.
		machine, err := getBrowserMachineForNic(ctx, nic.Name)
		if err != nil {
			return err
		}

		// 2. Verify if there's host associated with the machine of the nic.
		machinelses, err := inventory.QueryMachineLSEByPropertyName(ctx, "machine_ids", machine.Name, false)
		if err != nil {
			return errors.Annotate(err, "Fail to get the host of the machine that this nic is attached to").Err()
		}
		if machinelses == nil {
			logging.Debugf(ctx, "no associated host with the given nic %s", nic.GetName())
			return nil
		}
		machinelse := machinelses[0]
		if machinelse.Nic != nic.GetName() {
			return status.Errorf(codes.InvalidArgument, "Nic %s doesn't relate to any host (host %s is related to nic %s)", nic.GetName(), machinelse.GetHostname(), machinelse.Nic)
		}

		// 3. Verify if the hostname is already set with IP. if yes, remove the current binding.
		dhcp, err := configuration.GetDHCPConfig(ctx, machinelse.GetHostname())
		s, ok := status.FromError(err)
		if ok && s.Code() == codes.NotFound {
			logging.Debugf(ctx, "no associated dhcp with the given nic %s (%s)", nic.GetName(), machinelse.GetHostname())
			return nil
		}
		if err != nil {
			return errors.Annotate(err, "Fail to query dhcpHost").Err()
		}

		// 4. Update lse, dhcp and ip.
		machinelse.Nic = ""
		if _, err := inventory.BatchUpdateMachineLSEs(ctx, []*ufspb.MachineLSE{machinelse}); err != nil {
			return errors.Annotate(err, "Failed to clean nic name to machine lse").Err()
		}
		return deleteHostHelper(ctx, dhcp)
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to delete the nic host: %s", err)
		return nil, err
	}
	return nic, nil
}

// getBrowserMachineForNic return browser machine associated with the nic.
func getBrowserMachineForNic(ctx context.Context, nicName string) (*ufspb.Machine, error) {
	machines, err := registration.QueryMachineByPropertyName(ctx, "nic_ids", nicName, false)
	if err != nil {
		return nil, errors.Annotate(err, "Unable to query machine for nic %s", nicName).Err()
	}
	if machines == nil || len(machines) == 0 {
		errorMsg := fmt.Sprintf("No machine associated with the nic %s. Data discrepancy error.\n", nicName)
		return nil, status.Errorf(codes.Internal, errorMsg)
	}
	if len(machines) > 1 {
		errorMsg := fmt.Sprintf("More than one machine associated the nic %s. Data discrepancy error.\n", nicName)
		return nil, status.Errorf(codes.Internal, errorMsg)
	}
	return machines[0], nil
}

// removeNicFromBrowserMachines removes the nic info from browser machines and
// updates the machines in datastore.
// Must be called within a transaction as BatchUpdateMachines is a non-atomic operation
func removeNicFromBrowserMachines(ctx context.Context, machines []*ufspb.Machine, id string) ([]*ufspb.ChangeEvent, error) {
	changes := make([]*ufspb.ChangeEvent, 0)
	for _, machine := range machines {
		oldMachine := proto.Clone(machine).(*ufspb.Machine)
		if machine.GetChromeBrowserMachine() == nil {
			errorMsg := fmt.Sprintf("Machine %s is not a browser machine", machine.Name)
			return nil, status.Errorf(codes.FailedPrecondition, errorMsg)
		}
		nics := machine.GetChromeBrowserMachine().GetNics()
		nics = ufsUtil.RemoveStringEntry(nics, id)
		machine.GetChromeBrowserMachine().Nics = nics
		changes = append(changes, LogMachineChanges(oldMachine, machine)...)
	}
	_, err := registration.BatchUpdateMachines(ctx, machines)
	if err != nil {
		return nil, errors.Annotate(err, "Unable to remove nic information %s from machine", id).Err()
	}
	return changes, nil
}

// addNicToBrowserMachine adds the nic info to the browser machine and updates
// the machine in datastore.
// Must be called within a transaction as BatchUpdateMachines is a non-atomic operation
func addNicToBrowserMachine(ctx context.Context, machine *ufspb.Machine, nicName string) ([]*ufspb.ChangeEvent, error) {
	if machine == nil {
		return nil, status.Errorf(codes.FailedPrecondition, "Machine is nil")
	}
	if machine.GetChromeBrowserMachine() == nil {
		errorMsg := fmt.Sprintf("Machine %s is not a browser machine", machine.Name)
		return nil, status.Errorf(codes.FailedPrecondition, errorMsg)
	}
	nics := []string{nicName}
	if machine.GetChromeBrowserMachine().GetNics() != nil {
		nics = machine.GetChromeBrowserMachine().GetNics()
		nics = append(nics, nicName)
	}
	oldMachine := proto.Clone(machine).(*ufspb.Machine)
	machine.GetChromeBrowserMachine().Nics = nics
	_, err := registration.BatchUpdateMachines(ctx, []*ufspb.Machine{machine})
	if err != nil {
		return nil, errors.Annotate(err, "Unable to update machine %s with nic %s information", machine.Name, nicName).Err()
	}
	return LogMachineChanges(oldMachine, machine), nil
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
// 2. Get the machine associated with this nic
// 3. Update the machine by removing the association with this nic
func DeleteNic(ctx context.Context, id string) error {
	changes := LogNicChanges(&ufspb.Nic{Name: id}, nil)
	f := func(ctx context.Context) error {
		// 1. Delete the nic
		if err := registration.DeleteNic(ctx, id); err != nil {
			return errors.Annotate(err, "Unable to delete nic %s", id).Err()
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
			logging.Warningf(ctx, "More than one machine associated with the nic %s. Data discrepancy error.\n", id)
		}

		// 3. Remove the association between the machine and this nic.
		cs, err := removeNicFromBrowserMachines(ctx, machines, id)
		if err != nil {
			return err
		}
		changes = append(changes, cs...)
		return nil
	}

	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to delete entity in datastore: %s", err)
		return err
	}
	SaveChangeEvents(ctx, changes)
	return nil
}

// ImportNetworkInterfaces creates or updates a batch of nics, dracs, and dhcps in datastore
func ImportNetworkInterfaces(ctx context.Context, nics []*crimson.NIC, dracs []*crimson.DRAC, pageSize int) (*ufsds.OpResults, error) {
	var allRes ufsds.OpResults
	newNics, newDracs, dhcps, _, _ := ufsUtil.ProcessNetworkInterfaces(nics, dracs)
	// Please note that the importing here is not in one transaction, which
	// actually may cause data incompleteness. But as the importing job
	// will be triggered periodically, such incompleteness that's caused by
	// potential failure will be ignored.
	deleteNonExistingNics(ctx, newNics, pageSize)
	logging.Debugf(ctx, "Importing %d nics", len(newNics))
	for i := 0; ; i += pageSize {
		end := ufsUtil.Min(i+pageSize, len(newNics))
		res, err := registration.ImportNics(ctx, newNics[i:end])
		allRes = append(allRes, *res...)
		if err != nil {
			return &allRes, err
		}
		if i+pageSize >= len(newNics) {
			break
		}
	}
	deleteNonExistingDracs(ctx, newDracs, pageSize)
	logging.Debugf(ctx, "Importing %d dracs", len(newDracs))
	for i := 0; ; i += pageSize {
		end := ufsUtil.Min(i+pageSize, len(newDracs))
		res, err := registration.ImportDracs(ctx, newDracs[i:end])
		allRes = append(allRes, *res...)
		if err != nil {
			return &allRes, err
		}
		if i+pageSize >= len(newDracs) {
			break
		}
	}
	logging.Debugf(ctx, "Importing %d dhcps", len(dhcps))
	for i := 0; ; i += pageSize {
		end := ufsUtil.Min(i+pageSize, len(dhcps))
		res, err := configuration.ImportDHCPConfigs(ctx, dhcps[i:end])
		allRes = append(allRes, *res...)
		if err != nil {
			return &allRes, err
		}
		if i+pageSize >= len(dhcps) {
			break
		}
	}
	return &allRes, nil
}

func deleteNonExistingNics(ctx context.Context, nics []*ufspb.Nic, pageSize int) (*ufsds.OpResults, error) {
	resMap := make(map[string]bool)
	for _, r := range nics {
		resMap[r.GetName()] = true
	}
	resp, err := registration.GetAllNics(ctx)
	if err != nil {
		return nil, err
	}
	var toDelete []string
	for _, sr := range resp.Passed() {
		s := sr.Data.(*ufspb.Nic)
		if _, ok := resMap[s.GetName()]; !ok {
			toDelete = append(toDelete, s.GetName())
		}
	}
	logging.Debugf(ctx, "Deleting %d non-existing nics", len(toDelete))
	return deleteByPage(ctx, toDelete, pageSize, registration.DeleteNics), nil
}

func deleteNonExistingDracs(ctx context.Context, dracs []*ufspb.Drac, pageSize int) (*ufsds.OpResults, error) {
	resMap := make(map[string]bool)
	for _, r := range dracs {
		resMap[r.GetName()] = true
	}
	resp, err := registration.GetAllDracs(ctx)
	if err != nil {
		return nil, err
	}
	var toDelete []string
	for _, sr := range resp.Passed() {
		s := sr.Data.(*ufspb.Drac)
		if _, ok := resMap[s.GetName()]; !ok {
			toDelete = append(toDelete, s.GetName())
		}
	}
	logging.Debugf(ctx, "Deleting %d non-existing dracs", len(toDelete))
	logging.Debugf(ctx, "Deleting %d non-existing drac-related dhcps", len(toDelete))
	allRes := *deleteByPage(ctx, toDelete, pageSize, registration.DeleteDracs)
	allRes = append(allRes, *deleteByPage(ctx, toDelete, pageSize, configuration.DeleteDHCPs)...)
	return &allRes, nil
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

// validateCreateNic validates if a nic can be created
//
// check if the nic already exists
// checks if the machine and resources referenced by the nic does not exist
func validateCreateNic(ctx context.Context, nic *ufspb.Nic, machineName string) error {
	// 1. Check if nic already exists
	if err := resourceAlreadyExists(ctx, []*Resource{GetNicResource(nic.Name)}, nil); err != nil {
		return err
	}

	// Aggregate resource to check if machine does not exist
	resourcesNotFound := []*Resource{GetMachineResource(machineName)}
	// Aggregate resource to check if resources referenced by the nic does not exist
	if switchID := nic.GetSwitchInterface().GetSwitch(); switchID != "" {
		resourcesNotFound = append(resourcesNotFound, GetSwitchResource(switchID))
	}
	// 2. Check if resources does not exist
	return ResourceExist(ctx, resourcesNotFound, nil)
}

// validateUpdateNic validates if a nic can be updated
//
// checks if nic, machine and resources referecned by the nic does not exist
func validateUpdateNic(ctx context.Context, nic *ufspb.Nic, machineName string) error {
	// Aggregate resource to check if nic does not exist
	resourcesNotFound := []*Resource{GetNicResource(nic.Name)}
	// Aggregate resource to check if machine does not exist
	if machineName != "" {
		resourcesNotFound = append(resourcesNotFound, GetMachineResource(machineName))
	}
	// Aggregate resource to check if resources referenced by the nic does not exist
	if switchID := nic.GetSwitchInterface().GetSwitch(); switchID != "" {
		resourcesNotFound = append(resourcesNotFound, GetSwitchResource(switchID))
	}

	// Check if resources does not exist
	return ResourceExist(ctx, resourcesNotFound, nil)
}

// validateUpdateNicHost validates if a host can be added to a nic
func validateUpdateNicHost(ctx context.Context, nic *ufspb.Nic, vlanName string) error {
	if nic.GetMacAddress() == "" {
		return errors.New("mac address of nic hasn't been specified")
	}
	// Check if resources does not exist
	return ResourceExist(ctx, []*Resource{GetNicResource(nic.Name), GetVlanResource(vlanName)}, nil)
}
