// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"os"

	shivas "infra/fleet/lib/shivas"
)

func main() {

	// Host test
	hosts := []string{"build227-m9", "mac-4-g12"}
	host_info, err := shivas.GetHosts(hosts, []string{})
	if err != nil {
		os.Stderr.WriteString(err.Error())
		os.Exit(1)
	}
	fmt.Println(host_info)

	// Machine test
	machines := []string{"cr257-01-3930", "cr257-02-3930"}
	machine_info, err := shivas.GetMachines(machines, []string{})
	if err != nil {
		os.Stderr.WriteString(err.Error())
		os.Exit(1)
	}
	fmt.Println(machine_info)

	// VLAN test
	vlans := []string{"browser:512"}
	vlan_info, err := shivas.GetVlans(vlans, []string{})
	if err != nil {
		os.Stderr.WriteString(err.Error())
		os.Exit(1)
	}
	fmt.Println(vlan_info)

	// KVM test
	kvms := []string{"cr250-kvm1"}
	kvm_info, err := shivas.GetKvms(kvms, []string{})
	if err != nil {
		os.Stderr.WriteString(err.Error())
		os.Exit(1)
	}
	fmt.Println(kvm_info)

}
