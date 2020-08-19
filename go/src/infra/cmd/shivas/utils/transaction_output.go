// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"

	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// PrintMachineTransaction prints a machine update/delete transaction
func PrintMachineTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetMachine(ctx, &ufsAPI.GetMachineRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.MachineCollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get machine").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The machine before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}

// PrintDracTransaction prints a drac update/delete transaction
func PrintDracTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetDrac(ctx, &ufsAPI.GetDracRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.DracCollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get drac").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The drac before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}

// PrintNicTransaction prints a nic update/delete transaction
func PrintNicTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetNic(ctx, &ufsAPI.GetNicRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.NicCollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get nic").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The nic before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}

// PrintRackTransaction prints a rack update/delete transaction
func PrintRackTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetRack(ctx, &ufsAPI.GetRackRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.RackCollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get rack").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The rack before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}

// PrintKVMTransaction prints a kvm update/delete transaction
func PrintKVMTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetKVM(ctx, &ufsAPI.GetKVMRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.KVMCollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get kvm").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The kvm before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}

// PrintSwitchTransaction prints a switch update/delete transaction
func PrintSwitchTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetSwitch(ctx, &ufsAPI.GetSwitchRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.SwitchCollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get switch").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The switch before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}

// PrintHostTransaction prints a host update/delete transaction
func PrintHostTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetMachineLSE(ctx, &ufsAPI.GetMachineLSERequest{
		Name: ufsUtil.AddPrefix(ufsUtil.MachineLSECollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get host").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The host before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}

// PrintVMTransaction prints a vm update/delete transaction
func PrintVMTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetVM(ctx, &ufsAPI.GetVMRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.VMCollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get vm").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The vm before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}

// PrintVlanTransaction prints a vlan update/delete transaction
func PrintVlanTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetVlan(ctx, &ufsAPI.GetVlanRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.VlanCollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get vlan").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The vlan before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}

// PrintPlatformTransaction prints a platform update/delete transaction
func PrintPlatformTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetChromePlatform(ctx, &ufsAPI.GetChromePlatformRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.ChromePlatformCollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get chrome platform").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The chrome platform before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}

// PrintMachinePrototypeTransaction prints a machine prototype update/delete transaction
func PrintMachinePrototypeTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetMachineLSEPrototype(ctx, &ufsAPI.GetMachineLSEPrototypeRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.MachineLSEPrototypeCollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get machine lse prototype").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The machine lse prototype before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}

// PrintRackPrototypeTransaction prints a rack prototype update/delete transaction
func PrintRackPrototypeTransaction(ctx context.Context, ic ufsAPI.FleetClient, name string) error {
	res, err := ic.GetRackLSEPrototype(ctx, &ufsAPI.GetRackLSEPrototypeRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.RackLSEPrototypeCollection, name),
	})
	if err != nil {
		return errors.Annotate(err, "Failed to get rack lse prototype").Err()
	}
	if res == nil {
		return errors.Reason("The returned resp is empty").Err()
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	fmt.Println("The rack lse prototype before delete/update:")
	PrintProtoJSON(res, false)
	return nil
}
