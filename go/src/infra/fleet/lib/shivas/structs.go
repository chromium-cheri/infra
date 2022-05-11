// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package shivas

import "time"

type MachineData []struct {
	Name         string `json:"name"`
	SerialNumber string `json:"serialNumber"`
	Location     struct {
		Aisle       string `json:"aisle"`
		Row         string `json:"row"`
		Rack        string `json:"rack"`
		RackNumber  string `json:"rackNumber"`
		Shelf       string `json:"shelf"`
		Position    string `json:"position"`
		BarcodeName string `json:"barcodeName"`
		Zone        string `json:"zone"`
	} `json:"location"`
	ChromeBrowserMachine struct {
		DisplayName    string `json:"displayName"`
		ChromePlatform string `json:"chromePlatform"`
		KvmInterface   struct {
			Kvm      string `json:"kvm"`
			PortName string `json:"portName"`
		} `json:"kvmInterface"`
		RpmInterface     interface{} `json:"rpmInterface"`
		DeploymentTicket string      `json:"deploymentTicket"`
		Description      string      `json:"description"`
		NicObjects       []struct {
			Name            string    `json:"name"`
			MacAddress      string    `json:"macAddress"`
			UpdateTime      time.Time `json:"updateTime"`
			SwitchInterface struct {
				Switch   string `json:"switch"`
				PortName string `json:"portName"`
			} `json:"switchInterface"`
			Machine       string        `json:"machine"`
			Rack          string        `json:"rack"`
			Tags          []interface{} `json:"tags"`
			Zone          string        `json:"zone"`
			ResourceState string        `json:"resourceState"`
		} `json:"nicObjects"`
		DracObject interface{} `json:"dracObject"`
	} `json:"chromeBrowserMachine"`
	UpdateTime    time.Time     `json:"updateTime"`
	Realm         string        `json:"realm"`
	Tags          []interface{} `json:"tags"`
	ResourceState string        `json:"resourceState"`
	AssetTag      string        `json:"assetTag"`
}

type HostData []struct {
	Name                    string `json:"name"`
	MachineLsePrototype     string `json:"machineLsePrototype"`
	Hostname                string `json:"hostname"`
	ChromeBrowserMachineLse struct {
		Vms        []interface{} `json:"vms"`
		VMCapacity int           `json:"vmCapacity"`
		OsVersion  struct {
			Value       string `json:"value"`
			Description string `json:"description"`
			Image       string `json:"image"`
		} `json:"osVersion"`
		VirtualDatacenter string `json:"virtualDatacenter"`
	} `json:"chromeBrowserMachineLse"`
	Machines         []string      `json:"machines"`
	UpdateTime       time.Time     `json:"updateTime"`
	Nic              string        `json:"nic"`
	Vlan             string        `json:"vlan"`
	IP               string        `json:"ip"`
	Rack             string        `json:"rack"`
	Manufacturer     string        `json:"manufacturer"`
	Tags             []interface{} `json:"tags"`
	Zone             string        `json:"zone"`
	DeploymentTicket string        `json:"deploymentTicket"`
	Description      string        `json:"description"`
	ResourceState    string        `json:"resourceState"`
	Schedulable      bool          `json:"schedulable"`
}

type VlanData []struct {
	Name             string        `json:"name"`
	VlanAddress      string        `json:"vlanAddress"`
	CapacityIP       int           `json:"capacityIp"`
	UpdateTime       time.Time     `json:"updateTime"`
	Description      string        `json:"description"`
	ReservedIps      []interface{} `json:"reservedIps"`
	FreeStartIpv4Str string        `json:"freeStartIpv4Str"`
	FreeEndIpv4Str   string        `json:"freeEndIpv4Str"`
	ResourceState    string        `json:"resourceState"`
	VlanNumber       string        `json:"vlanNumber"`
	Zones            []string      `json:"zones"`
	Realm            string        `json:"realm"`
	Tags             []interface{} `json:"tags"`
}

type KvmData []struct {
	Name           string        `json:"name"`
	MacAddress     string        `json:"macAddress"`
	ChromePlatform string        `json:"chromePlatform"`
	CapacityPort   int           `json:"capacityPort"`
	UpdateTime     time.Time     `json:"updateTime"`
	Rack           string        `json:"rack"`
	Tags           []interface{} `json:"tags"`
	Zone           string        `json:"zone"`
	Description    string        `json:"description"`
	ResourceState  string        `json:"resourceState"`
}
