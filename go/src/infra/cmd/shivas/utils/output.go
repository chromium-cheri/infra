// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	fleet "infra/unifiedfleet/api/v1/proto"
	UfleetUtil "infra/unifiedfleet/app/util"
)

var (
	switchTitle     = []string{"Switch Name", "CapacityPort", "UpdateTime"}
	machineTitle    = []string{"Machine Name", "Lab", "Rack", "Aisle", "Row", "Rack Number", "Shelf", "Position", "DisplayName", "ChromePlatform", "Nic", "KVM", "KVM Port", "RPM", "RPM Port", "Switch", "Switch Port", "Drac", "DeploymentTicket", "Description", "Realm", "UpdateTime"}
	machinelseTitle = []string{"MachineLSE Name", "Machines", "MachineLSEPrototype", "Hostname", "VM Names", "RPM", "RPM Port", "Switch", "Switch Port", "DUT Hostname", "Servo Hostname", "Servo Port", "Servo Serial", "Servo Type", "Pools", "Chameleon Peripherals", "Audio Board", "Cameras", "Audio Box", "Atrus", "Wificell", "AntennaConnection", "Router", "Touch Mimo", "Carrier", "Camerabox", "Chaos", "Cables", "Camerabox", "Vlan", "UpdateTime"}
)

// TimeFormat for all timestamps handled by shivas
var timeFormat = "2006-01-02-15:04:05"

// The tab writer which defines the write format
var tw = tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

// The io writer for json output
var bw = bufio.NewWriter(os.Stdout)

// PrintProtoJSON prints the output as json
func PrintProtoJSON(pm proto.Message) {
	defer bw.Flush()
	m := jsonpb.Marshaler{
		EnumsAsInts: false,
		Indent:      "\t",
	}
	if err := m.Marshal(bw, pm); err != nil {
		fmt.Println("Failed to marshal JSON")
	}
	fmt.Println()
}

// printTitle prints the title fields in table form.
func printTitle(title []string) {
	for _, s := range title {
		fmt.Fprint(tw, fmt.Sprintf("%s\t", s))
	}
	fmt.Fprintln(tw)
}

// PrintSwitches prints the all switches in table form.
func PrintSwitches(switches []*fleet.Switch) {
	defer tw.Flush()
	printTitle(switchTitle)
	for _, s := range switches {
		printSwitch(s)
	}
}

func printSwitch(s *fleet.Switch) {
	var ts string
	if t, err := ptypes.Timestamp(s.GetUpdateTime()); err == nil {
		ts = t.Format(timeFormat)
	}
	//s.Name = UfleetUtil.RemovePrefix(s.Name)
	out := fmt.Sprintf("%s\t%d\t%s\t", s.GetName(), s.GetCapacityPort(), ts)
	fmt.Fprintln(tw, out)
}

// PrintSwitchesJSON prints the switch details in json format.
func PrintSwitchesJSON(switches []*fleet.Switch) {
	for _, s := range switches {
		//s.Name = UfleetUtil.RemovePrefix(s.Name)
		PrintProtoJSON(s)
	}
}

// PrintMachines prints the all machines in table form.
func PrintMachines(machines []*fleet.Machine) {
	defer tw.Flush()
	printTitle(machineTitle)
	for _, m := range machines {
		printMachine(m)
	}
}

func printMachine(m *fleet.Machine) {
	var ts string
	if t, err := ptypes.Timestamp(m.GetUpdateTime()); err == nil {
		ts = t.Format(timeFormat)
	}
	m.Name = UfleetUtil.RemovePrefix(m.Name)
	out := fmt.Sprintf("%s\t", m.GetName())
	out = fmt.Sprintf("%s%s\t", out, m.GetLocation().GetLab())
	out = fmt.Sprintf("%s%s\t", out, m.GetLocation().GetRack())
	out = fmt.Sprintf("%s%s\t", out, m.GetLocation().GetAisle())
	out = fmt.Sprintf("%s%s\t", out, m.GetLocation().GetRow())
	out = fmt.Sprintf("%s%s\t", out, m.GetLocation().GetRackNumber())
	out = fmt.Sprintf("%s%s\t", out, m.GetLocation().GetShelf())
	out = fmt.Sprintf("%s%s\t", out, m.GetLocation().GetPosition())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeBrowserMachine().GetDisplayName())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeBrowserMachine().GetChromePlatform())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeBrowserMachine().GetNic())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeBrowserMachine().GetKvmInterface().GetKvm())
	out = fmt.Sprintf("%s%d\t", out, m.GetChromeBrowserMachine().GetKvmInterface().GetPort())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeBrowserMachine().GetRpmInterface().GetRpm())
	out = fmt.Sprintf("%s%d\t", out, m.GetChromeBrowserMachine().GetRpmInterface().GetPort())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeBrowserMachine().GetNetworkDeviceInterface().GetSwitch())
	out = fmt.Sprintf("%s%d\t", out, m.GetChromeBrowserMachine().GetNetworkDeviceInterface().GetPort())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeBrowserMachine().GetDrac())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeBrowserMachine().GetDeploymentTicket())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeBrowserMachine().GetDescription())
	out = fmt.Sprintf("%s%s\t", out, m.GetRealm())
	out = fmt.Sprintf("%s%s\t", out, ts)
	fmt.Fprintln(tw, out)
}

// PrintMachinesJSON prints the machine details in json format.
func PrintMachinesJSON(machines []*fleet.Machine) {
	for _, m := range machines {
		m.Name = UfleetUtil.RemovePrefix(m.Name)
		PrintProtoJSON(m)
	}
}

// PrintMachineLSEs prints the all machinelses in table form.
func PrintMachineLSEs(machinelses []*fleet.MachineLSE) {
	defer tw.Flush()
	printTitle(machinelseTitle)
	for _, m := range machinelses {
		printMachineLSE(m)
	}
}

func printMachineLSE(m *fleet.MachineLSE) {
	var ts string
	if t, err := ptypes.Timestamp(m.GetUpdateTime()); err == nil {
		ts = t.Format(timeFormat)
	}
	m.Name = UfleetUtil.RemovePrefix(m.Name)
	out := fmt.Sprintf("%s\t", m.GetName())
	out = fmt.Sprintf("%s%s\t", out, m.GetMachines())
	out = fmt.Sprintf("%s%s\t", out, m.GetMachineLsePrototype())
	out = fmt.Sprintf("%s%s\t", out, m.GetHostname())
	vms := m.GetChromeBrowserMachineLse().GetVms()
	var vmNames string
	for _, vm := range vms {
		vmNames = fmt.Sprintf("%s%s,", vmNames, vm.GetName())
	}
	out = fmt.Sprintf("%s%s\t", out, strings.TrimSuffix(vmNames, ","))
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetRpmInterface().GetRpm())
	out = fmt.Sprintf("%s%d\t", out, m.GetChromeosMachineLse().GetDut().GetRpmInterface().GetPort())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetNetworkDeviceInterface().GetSwitch())
	out = fmt.Sprintf("%s%d\t", out, m.GetChromeosMachineLse().GetDut().GetNetworkDeviceInterface().GetPort())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetHostname())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetServo().GetServoHostname())
	out = fmt.Sprintf("%s%d\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetServo().GetServoPort())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetServo().GetServoSerial())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetServo().GetServoType())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPools())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().GetChameleonPeripherals())
	out = fmt.Sprintf("%s%t\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().GetAudioBoard())
	cameras := m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetConnectedCamera()
	var cameraNames string
	for _, camera := range cameras {
		cameraNames = fmt.Sprintf("%s%s,", cameraNames, camera.GetCameraType())
	}
	out = fmt.Sprintf("%s%s\t", out, strings.TrimSuffix(cameraNames, ","))
	out = fmt.Sprintf("%s%t\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetAudio().GetAudioBox())
	out = fmt.Sprintf("%s%t\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetAudio().GetAtrus())
	out = fmt.Sprintf("%s%t\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetWifi().GetWificell())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetWifi().GetAntennaConn())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetWifi().GetRouter())
	out = fmt.Sprintf("%s%t\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetTouch().GetMimo())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetCarrier())
	out = fmt.Sprintf("%s%t\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetCamerabox())
	out = fmt.Sprintf("%s%t\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChaos())
	cables := m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetCable()
	var cableNames string
	for _, cable := range cables {
		cableNames = fmt.Sprintf("%s%s,", cableNames, cable.GetType())
	}
	out = fmt.Sprintf("%s%s\t", out, strings.TrimSuffix(cableNames, ","))
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetCameraboxInfo().GetFacing())
	out = fmt.Sprintf("%s%s\t", out, m.GetChromeosMachineLse().GetServer().GetSupportedRestrictedVlan())
	out = fmt.Sprintf("%s%s\t", out, ts)
	fmt.Fprintln(tw, out)
}

// PrintMachineLSEsJSON prints the machinelse details in json format.
func PrintMachineLSEsJSON(machinelses []*fleet.MachineLSE) {
	for _, m := range machinelses {
		m.Name = UfleetUtil.RemovePrefix(m.Name)
		PrintProtoJSON(m)
	}
}
