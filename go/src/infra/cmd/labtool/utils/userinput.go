// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"bufio"
	"fmt"
	"io/ioutil"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	fleet "infra/unifiedfleet/api/v1/proto"
	chromeos "infra/unifiedfleet/api/v1/proto/chromeos/lab"
)

// Resource contains the fleet entity to be checked and the ID and Kind
type Input struct {
	Key      string
	Desc     string
	Required bool
}

// GetInteractiveInput collects the scanned string list.
func GetInteractiveInput() []string {
	inputs := make([]string, 0)
	fmt.Print("Please scan: ")
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		iput := scanner.Text()
		if iput == "" {
			break
		}
		inputs = append(inputs, iput)
		fmt.Print("Continue (please enter without scanning if you finish): ")
	}
	return inputs
}

// GetSwitchInteractiveInput get switch input in interactive mode
func GetSwitchInteractiveInput(s *fleet.Switch)  {
	inputs := make([]*Input, 0, 2)
	inputs = append(inputs, &Input{
		Key:      "Name",
		Required: true,
	})
	inputs = append(inputs, &Input{
		Key:      "CapacityPort",
		Required: false,
	})
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Please enter the details: ")
	for _, input := range inputs {
		fmt.Print(input.Key, ": ")
		for scanner.Scan() {
			value := scanner.Text()
			if value == "" && input.Required {
				fmt.Println(input.Key, "is a required field. It cannot be blank/empty.")
				fmt.Print(input.Key, ": ")
				continue
			}
			if value == "" {
				break
			}
			switch input.Key {
			case "Name":
				s.Name = value
			case "CapacityPort":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil {
					panic(err)
				}
				s.CapacityPort = int32(i)
			}
			break
		}
	}
	return s
}

func GetMachineInteractiveInput(machine *fleet.Machine)  {
	input := &Input{
		Key:      "Name",
		Required: true,
	}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Please enter the details: ")
	for input != nil {
		if input.Desc != "" {
			fmt.Println(input.Desc)
		}
		fmt.Print(input.Key, ": ")
		for scanner.Scan() {
			value := scanner.Text()
			if value == "" && input.Required {
				fmt.Println(input.Key, "is a required field. It cannot be blank/empty.")
				fmt.Print(input.Key, ": ")
				continue
			}

			switch input.Key {
			case "Name":
				machine.Name = value
				input = &Input{
					Key:      "Lab",
					Desc:     "\n Choose a Lab \n" + createKeyValuePairs(fleet.Lab_name),
					Required: true,
				}
			case "Lab":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 12 {
					input = &Input{
						Key:      "Lab",
						Desc:     "\n Wrong Input!!\nChoose a Lab \n" + createKeyValuePairs(fleet.Lab_name),
						Required: true,
					}
					break
				}
				machine.Location = &fleet.Location{
					Lab: toLab(int32(i))
				}
				if machine.Location.Lab == fleet.Lab_LAB_UNSPECIFIED {
					input = &Input{
						Key:      "Browser/OS LAB",
						Desc:     "\nChoose a Lab\n1. Browser Lab\n2. OS Lab\n",
						Required: true,
					}
				} else if i >= 7 && i <= 11 {
					input = &Input{
						Key:      "Rack Number",
						Required: false,
					}
					machine.Device = &fleet.Machine_ChromeBrowserMachine{
						ChromeBrowserMachine: &fleet.ChromeBrowserMachine{},
					}
				} else {
					input = &Input{
						Key:      "Aisle",
						Required: false,
					}
					machine.Device = &fleet.Machine_ChromeosMachine{
						ChromeosMachine: &fleet.ChromeOSMachine{},
					}
				}
			case "Browser/OS LAB":
				if value == "1" {
					input = &Input{
						Key:      "Rack Number",
						Required: false,
					}
					machine.Device = &fleet.Machine_ChromeBrowserMachine{
						ChromeBrowserMachine: &fleet.ChromeBrowserMachine{},
					}
				} else if value == "2" {
					input = &Input{
						Key:      "Aisle",
						Required: false,
					}
					machine.Device = &fleet.Machine_ChromeosMachine{
						ChromeosMachine: &fleet.ChromeOSMachine{},
					}
				} else {
					input = &Input{
						Key:      "Browser/OS LAB",
						Desc:     "\nWrong Input!!\nChoose a Lab\n1. Browser Lab\n2. OS Lab\n",
						Required: true,
					}
				}
			case "Aisle":
				machine.Location.Aisle = value
				input = &Input{
					Key:      "Row",
					Required: false,
				}
			case "Row":
				machine.Location.Row = value
				input = &Input{
					Key:      "Rack",
					Required: false,
				}
			case "Rack":
				machine.Location.Rack = value
				input = &Input{
					Key:      "Shelf",
					Required: false,
				}
			case "Shelf":
				machine.Location.Shelf = value
				input = &Input{
					Key:      "Position",
					Required: false,
				}
			case "Position":
				machine.Location.Position = value
				input = &Input{
					Key:      "Realm",
					Required: false,
				}
			case "Rack Number":
				machine.Location.RackNumber = value
				input = &Input{
					Key:      "DisplayName",
					Required: false,
				}
			case "DisplayName":
				machine.GetChromeBrowserMachine().DisplayName = value
				input = &Input{
					Key:      "ChromePlatform",
					Required: false,
				}
			case "ChromePlatform":
				machine.GetChromeBrowserMachine().ChromePlatform = value
				input = &Input{
					Key:      "Nic",
					Required: false,
				}
			case "Nic":
				machine.GetChromeBrowserMachine().Nic = value
				input = &Input{
					Key:      "KVM",
					Required: false,
				}
			case "KVM":
				machine.GetChromeBrowserMachine().KvmInterface = &fleet.KVMInterface{}
				machine.GetChromeBrowserMachine().KvmInterface.Kvm = value
				if value != "" {
					input = &Input{
						Key:      "KVM Port",
						Required: false,
					}
				} else {
					input = &Input{
						Key:      "RPM",
						Required: false,
					}
				}
			case "KVM Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:      "KVM Port",
							Desc:     "\n Wrong Input!!\n",
							Required: false,
						}
						break
					}
					machine.GetChromeBrowserMachine().KvmInterface.Port = int32(i)
				}
				input = &Input{
					Key:      "RPM",
					Required: false,
				}
			case "RPM":
				machine.GetChromeBrowserMachine().RpmInterface = &fleet.RPMInterface{}
				machine.GetChromeBrowserMachine().RpmInterface.Rpm = value
				if value != "" {
					input = &Input{
						Key:      "RPM Port",
						Required: false,
					}
				} else {
					input = &Input{
						Key:      "Switch",
						Required: false,
					}
				}
			case "RPM Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:      "RPM Port",
							Desc:     "\n Wrong Input!!\n",
							Required: false,
						}
						break
					}
					machine.GetChromeBrowserMachine().RpmInterface.Port = int32(i)
				}
				input = &Input{
					Key:      "Switch",
					Required: false,
				}
			case "Switch":
				machine.GetChromeBrowserMachine().NetworkDeviceInterface = &fleet.SwitchInterface{}
				machine.GetChromeBrowserMachine().NetworkDeviceInterface.Switch = value
				if value != "" {
					input = &Input{
						Key:      "Switch Port",
						Required: false,
					}
				} else {
					input = &Input{
						Key:      "Drac",
						Required: false,
					}
				}
			case "Switch Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:      "Switch Port",
							Desc:     "\n Wrong Input!!\n",
							Required: false,
						}
						break
					}
					machine.GetChromeBrowserMachine().NetworkDeviceInterface.Port = int32(i)
				}
				input = &Input{
					Key:      "Drac",
					Required: false,
				}
			case "Drac":
				machine.GetChromeBrowserMachine().Drac = value
				input = &Input{
					Key:      "DeploymentTicket",
					Required: false,
				}
			case "DeploymentTicket":
				machine.GetChromeBrowserMachine().DeploymentTicket = value
				input = &Input{
					Key:      "Description",
					Required: false,
				}
			case "Description":
				machine.GetChromeBrowserMachine().Description = value
				input = &Input{
					Key:      "Realm",
					Required: false,
				}
			case "Realm":
				machine.Realm = value
				input = nil
			}
			break
		}
	}
}

func GetMachinelseInteractiveInput(machinelse *fleet.MachineLSE) {
	input := &Input{
		Key:      "Name",
		Required: true,
	}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Please enter the details: ")
	for input != nil {
		if input.Desc != "" {
			fmt.Println(input.Desc)
		}
		fmt.Print(input.Key, ": ")
		for scanner.Scan() {
			value := scanner.Text()
			if value == "" && input.Required {
				fmt.Println(input.Key, "is a required field. It cannot be blank/empty.")
				fmt.Print(input.Key, ": ")
				continue
			}

			switch input.Key {
			// MachineLSE
			case "Name":
				machinelse.Name = value
				input = &Input{
					Key:      "MachineLSEPrototype",
					Required: false,
				}
			case "MachineLSEPrototype":
				machinelse.MachineLsePrototype = value
				input = &Input{
					Key:      "Hostname",
					Required: false,
				}
			case "Hostname":
				machinelse.Hostname = value
				input = &Input{
					Key:      "Browser/OS LAB",
					Desc:     "\nChoose a Lab\n1. Browser Lab\n2. OS Lab\n",
					Required: true,
				}
			case "Browser/OS LAB":
				if value == "1" {
					input = &Input{
						Key:      "VM (y/n)",
						Desc:     "\nDo you want to enter a VM?\n",
						Required: true,
					}
					machinelse.Lse = &fleet.MachineLSE_ChromeBrowserMachineLse{
						ChromeBrowserMachineLse: &fleet.ChromeBrowserMachineLSE{},
					}
				} else if value == "2" {
					input = &Input{
						Key:      "DUT or Server",
						Desc:     "\nChoose an option\n1. DUT\n2. Server\n",
						Required: true,
					}
					machinelse.Lse = &fleet.MachineLSE_ChromeosMachineLse{
						ChromeosMachineLse: &fleet.ChromeOSMachineLSE{},
					}
				} else {
					input = &Input{
						Key:      "Browser/OS LAB",
						Desc:     "\nWrong Input!!\nChoose a Lab\n1. Browser Lab\n2. OS Lab\n",
						Required: true,
					}
				}
			// ChromeBrowserMachineLSE
			// repeated VMs
			case "VM (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					if machinelse.GetChromeBrowserMachineLse().GetVms() == nil {
						machinelse.GetChromeBrowserMachineLse().Vms = make([]*fleet.VM, 0, 0)
					}
					input = &Input{
						Key:      "VM Name",
						Required: false,
					}
				} else if value == "n" {
					input = &Input{
						Key:      "MachineID (y/n)",
						Desc:     "\nDo you want to enter a MachineID?\n",
						Required: true,
					}
				} else {
					input = &Input{
						Key:      "VM (y/n)",
						Desc:     "\n Wrong Input!!\nDo you want to enter a VM?\n",
						Required: true,
					}
				}
			case "VM Name":
				vm := &fleet.VM{
					Name: value,
				}
				vms := machinelse.GetChromeBrowserMachineLse().GetVms()
				vms = append(vms, vm)
				machinelse.GetChromeBrowserMachineLse().Vms = vms
				input = &Input{
					Key:      "VM OS Version",
					Required: false,
				}
			case "VM OS Version":
				vms := machinelse.GetChromeBrowserMachineLse().GetVms()
				vm := vms[len(vms)-1]
				vm.OsVersion = &fleet.OSVersion{
					Value: value,
				}
				input = &Input{
					Key:      "VM OS Description",
					Required: false,
				}
			case "VM OS Description":
				vms := machinelse.GetChromeBrowserMachineLse().GetVms()
				vm := vms[len(vms)-1]
				vm.GetOsVersion().Description = value
				input = &Input{
					Key:      "VM Mac Address",
					Required: false,
				}
			case "VM Mac Address":
				vms := machinelse.GetChromeBrowserMachineLse().GetVms()
				vm := vms[len(vms)-1]
				vm.MacAddress = value
				input = &Input{
					Key:      "VM Hostname",
					Required: false,
				}
			case "VM Hostname":
				vms := machinelse.GetChromeBrowserMachineLse().GetVms()
				vm := vms[len(vms)-1]
				vm.Hostname = value
				input = &Input{
					Key:      "VM (y/n)",
					Desc:     "\nDo you want to enter one more VM?\n",
					Required: true,
				}
			// ChromeOSMachineLSE
			case "DUT or Server":
				if value == "1" {
					input = &Input{
						Key:      "RPM",
						Required: false,
					}
					machinelse.GetChromeosMachineLse().ChromeosLse = &fleet.ChromeOSMachineLSE_Dut{
						Dut: &fleet.ChromeOSDeviceLSE{},
					}
				} else if value == "2" {
					input = &Input{
						Key:      "Vlan",
						Required: false,
					}
					machinelse.GetChromeosMachineLse().ChromeosLse = &fleet.ChromeOSMachineLSE_Server{
						Server: &fleet.ChromeOSServerLSE{},
					}
				} else {
					input = &Input{
						Key:      "DUT or Server",
						Desc:     "\nWrong input!!\n\nChoose an option\n1. DUT\n2. Server\n",
						Required: true,
					}
				}
			// ChromeOSDeviceLSE
			// RPMInterface
			case "RPM":
				machinelse.GetChromeosMachineLse().GetDut().RpmInterface = &fleet.RPMInterface{
					Rpm: value,
				}
				if value != "" {
					input = &Input{
						Key:      "RPM Port",
						Required: false,
					}
				} else {
					input = &Input{
						Key:      "Switch",
						Required: false,
					}
				}
			case "RPM Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:      "RPM Port",
							Desc:     "\n Wrong Input!!\n",
							Required: false,
						}
						break
					}
					machinelse.GetChromeosMachineLse().GetDut().GetRpmInterface().Port = int32(i)
				}
				input = &Input{
					Key:      "Switch",
					Required: false,
				}
			// SwitchInterface
			case "Switch":
				machinelse.GetChromeosMachineLse().GetDut().NetworkDeviceInterface = &fleet.SwitchInterface{
					Switch: value,
				}
				if value != "" {
					input = &Input{
						Key:      "Switch Port",
						Required: false,
					}
				} else {
					input = &Input{
						Key:      "DUT Config (y/n)",
						Desc:     "\nDo you want to enter DUT Config info?\n",
						Required: true,
					}
				}
			case "Switch Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:      "Switch Port",
							Desc:     "\n Wrong Input!!\n",
							Required: false,
						}
						break
					}
					machinelse.GetChromeosMachineLse().GetDut().GetNetworkDeviceInterface().Port = int32(i)
				}
				input = &Input{
					Key:      "DUT Config (y/n)",
					Desc:     "\nDo you want to enter DUT Config info?\n",
					Required: true,
				}
			// DeviceUnderTest
			case "DUT Config (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					input = &Input{
						Key:      "DUT Hostname",
						Required: false,
					}
				} else if value == "n" {
					input = &Input{
						Key:      "MachineID (y/n)",
						Desc:     "\nDo you want to enter a MachineID?\n",
						Required: true,
					}
				} else {
					input = &Input{
						Key:      "DUT Config (y/n)",
						Desc:     "\nWrong Input!!\n\nDo you want to enter DUT Config info?\n",
						Required: true,
					}
				}
			case "DUT Hostname":
				machinelse.GetChromeosMachineLse().GetDut().Config = &chromeos.DeviceUnderTest{
					Hostname: value,
				}
				input = &Input{
					Key:      "Servo Hostname",
					Required: false,
				}
			// Pheripherals
			// Servo
			case "Servo Hostname":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().Peripherals = &chromeos.Peripherals{
					Servo: &chromeos.Servo{
						ServoHostname: value,
					},
					Rpm: &chromeos.RPM{
						PowerunitName:   machinelse.GetChromeosMachineLse().GetDut().GetRpmInterface().GetRpm(),
						PowerunitOutlet: fmt.Sprint(machinelse.GetChromeosMachineLse().GetDut().GetRpmInterface().GetPort()),
					},
				}
				input = &Input{
					Key:      "Servo Port",
					Required: false,
				}
			case "Servo Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:      "Servo Port",
							Desc:     "\n Wrong Input!!\n",
							Required: false,
						}
						break
					}
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetServo().ServoPort = int32(i)
				}
				input = &Input{
					Key:      "Servo Serial",
					Required: false,
				}
			case "Servo Serial":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetServo().ServoSerial = value
				input = &Input{
					Key:      "Servo Type",
					Required: false,
				}
			case "Servo Type":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetServo().ServoType = value
				input = &Input{
					Key:      "Pools (y/n)",
					Desc:     "\nDo you want to enter a Pool?\n",
					Required: true,
				}
			// repeated pools
			case "Pools (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					if machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPools() == nil {
						machinelse.GetChromeosMachineLse().GetDut().GetConfig().Pools = make([]string, 0, 0)
					}
					input = &Input{
						Key:      "Pools",
						Required: false,
					}
				} else if value == "n" {
					input = &Input{
						Key:      "ACS Lab (y/n)",
						Desc:     "\nDo you want to enter ACS lab info?\n",
						Required: true,
					}
				} else {
					input = &Input{
						Key:      "Pools (y/n)",
						Desc:     "\n Wrong Input!!\nDo you want to enter a Pool?\n",
						Required: true,
					}
				}
			case "Pools":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().Pools = append(machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPools(), value)
				input = &Input{
					Key:      "Pools (y/n)",
					Desc:     "\nDo you want to enter one more Pool?\n",
					Required: true,
				}
			case "ACS Lab (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					input = &Input{
						Key:      "Chameleon Peripherals (y/n)",
						Desc:     "\nDo you want to enter a Chameleon Peripheral?\n",
						Required: true,
					}
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Chameleon = &chromeos.Chameleon{}
				} else if value == "n" {
					input = &Input{
						Key:      "MachineID (y/n)",
						Desc:     "\nDo you want to enter a MachineID?\n",
						Required: true,
					}
				} else {
					input = &Input{
						Key:      "ACS Lab (y/n)",
						Desc:     "\nWrong Input!!\n\nDo you want to enter ACS lab info?\n",
						Required: true,
					}
				}
				// repeated enum Chameleon Peripherals
			case "Chameleon Peripherals (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					if machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().ChameleonPeripherals == nil {
						machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().ChameleonPeripherals = make([]chromeos.ChameleonType, 0, 0)
					}
					input = &Input{
						Key:      "Chameleon Peripheral",
						Desc:     "\n Choose a ChameleonType \n" + createKeyValuePairs(chromeos.ChameleonType_name),
						Required: true,
					}
				} else if value == "n" {
					input = &Input{
						Key:      "Audio Board (y/n)",
						Required: true,
					}
				} else {
					input = &Input{
						Key:      "Chameleon Peripherals (y/n)",
						Desc:     "\nWrong Input!!\nDo you want to enter a Chameleon Peripheral?\n",
						Required: true,
					}
				}
			case "Chameleon Peripheral":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 8 {
					input = &Input{
						Key:      "Chameleon Peripheral",
						Desc:     "\nWrong Input!!\n\n Choose a ChameleonType \n" + createKeyValuePairs(chromeos.ChameleonType_name),
						Required: true,
					}
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().ChameleonPeripherals =
					append(machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().GetChameleonPeripherals(), toChameleonType(int32(i)))
				input = &Input{
					Key:      "Chameleon Peripherals (y/n)",
					Desc:     "\nDo you want to enter one more Chameleon Peripheral?\n",
					Required: true,
				}
			// bool Audio Board
			case "Audio Board (y/n)":
				input = &Input{
					Key:      "Camera (y/n)",
					Desc:     "\nDo you want to enter a Camera?\n",
					Required: true,
				}
				value = strings.ToLower(value)
				if value == "y" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().AudioBoard = true
				} else if value == "n" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().AudioBoard = false
				} else {
					input = &Input{
						Key:      "Audio Board (y/n)",
						Desc:     "\nWrong input!!\n",
						Required: true,
					}
				}
			// repeated enum Camera
			case "Camera (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					if machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().ConnectedCamera == nil {
						machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().ConnectedCamera = make([]*chromeos.Camera, 0, 0)
					}
					input = &Input{
						Key:      "Camera",
						Desc:     "\n Choose a CameraType \n" + createKeyValuePairs(chromeos.CameraType_name),
						Required: true,
					}
				} else if value == "n" {
					input = &Input{
						Key:      "Audio Box (y/n)",
						Required: true,
					}
				} else {
					input = &Input{
						Key:      "Camera (y/n)",
						Desc:     "\nWrong Input!!\nDo you want to enter a Camera?\n",
						Required: true,
					}
				}
			case "Camera":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 2 {
					input = &Input{
						Key:      "Camera",
						Desc:     "\nWrong Input!!\n\n Choose a CameraType \n" + createKeyValuePairs(chromeos.CameraType_name),
						Required: true,
					}
					break
				}
				camera := &chromeos.Camera{
					CameraType: toCameraType(int32(i)),
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().ConnectedCamera =
					append(machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetConnectedCamera(), camera)
				input = &Input{
					Key:      "Camera (y/n)",
					Desc:     "\nDo you want to enter one more Camera?\n",
					Required: true,
				}
			// bool Audio Box
			case "Audio Box (y/n)":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Audio = &chromeos.Audio{
					AudioBox: false,
					Atrus:    false,
				}
				input = &Input{
					Key:      "Atrus (y/n)",
					Required: true,
				}
				value = strings.ToLower(value)
				if value == "y" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetAudio().AudioBox = true
				} else if value != "n" {
					input = &Input{
						Key:      "Audio Box (y/n)",
						Desc:     "\nWrong input!!\n",
						Required: true,
					}
				}
			// bool Artus
			case "Atrus (y/n)":
				value = strings.ToLower(value)
				input = &Input{
					Key:      "Wificell (y/n)",
					Required: true,
				}
				if value == "y" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetAudio().Atrus = true
				} else if value != "n" {
					input = &Input{
						Key:      "Atrus (y/n)",
						Desc:     "\nWrong input!!\n",
						Required: true,
					}
				}
			// bool Wificell
			case "Wificell (y/n)":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Wifi = &chromeos.Wifi{
					Wificell: false,
				}
				input = &Input{
					Key:      "AntennaConnection",
					Desc:     "\n Choose an AntennaConnection \n" + createKeyValuePairs(chromeos.Wifi_AntennaConnection_name),
					Required: true,
				}
				value = strings.ToLower(value)
				if value == "y" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetWifi().Wificell = true
				} else if value != "n" {
					input = &Input{
						Key:      "Wificell (y/n)",
						Desc:     "\nWrong input!!\n",
						Required: true,
					}
				}
			// enum AntennaConnection
			case "AntennaConnection":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 2 {
					input = &Input{
						Key:      "AntennaConnection",
						Desc:     "\nWrong Input!!\n\n Choose an AntennaConnection \n" + createKeyValuePairs(chromeos.Wifi_AntennaConnection_name),
						Required: true,
					}
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetWifi().AntennaConn = toAntennaConnection(int32(i))
				input = &Input{
					Key:      "Router",
					Desc:     "\n Choose a Router \n" + createKeyValuePairs(chromeos.Wifi_Router_name),
					Required: true,
				}
			// enum Router
			case "Router":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 2 {
					input = &Input{
						Key:      "Router",
						Desc:     "\nWrong Input!!\n\n Choose a Router \n" + createKeyValuePairs(chromeos.Wifi_Router_name),
						Required: true,
					}
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetWifi().Router = toRouter(int32(i))
				input = &Input{
					Key:      "Touch Mimo (y/n)",
					Required: true,
				}
			// bool Touch Mimo
			case "Touch Mimo (y/n)":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Touch = &chromeos.Touch{
					Mimo: false,
				}
				input = &Input{
					Key:      "Carrier",
					Required: false,
				}
				value = strings.ToLower(value)
				if value == "y" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetTouch().Mimo = true
				} else if value != "n" {
					input = &Input{
						Key:      "Touch Mimo (y/n)",
						Desc:     "\nWrong input!!\n",
						Required: true,
					}
				}
			case "Carrier":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Carrier = value
				input = &Input{
					Key:      "Camerabox (y/n)",
					Required: false,
				}
			// bool CameraBox
			case "Camerabox (y/n)":
				input = &Input{
					Key:      "Chaos (y/n)",
					Required: false,
				}
				value = strings.ToLower(value)
				if value == "y" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Camerabox = true
				} else if value == "n" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Camerabox = false
				} else {
					input = &Input{
						Key:      "Camerabox (y/n)",
						Desc:     "\nWrong input!!\n",
						Required: true,
					}
				}
			// bool chaos
			case "Chaos (y/n)":
				input = &Input{
					Key:      "Cable (y/n)",
					Desc:     "\nDo you want to enter a Cable?\n",
					Required: true,
				}
				value = strings.ToLower(value)
				if value == "y" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Chaos = true
				} else if value == "n" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Chaos = false
				} else {
					input = &Input{
						Key:      "Chaos (y/n)",
						Desc:     "\nWrong input!!\n",
						Required: true,
					}
				}
			// repeated enum Cable
			case "Cable (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					if machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Cable == nil {
						machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Cable = make([]*chromeos.Cable, 0, 0)
					}
					input = &Input{
						Key:      "Cable",
						Desc:     "\n Choose a Cable \n" + createKeyValuePairs(chromeos.CableType_name),
						Required: true,
					}
				} else if value == "n" {
					input = &Input{
						Key:      "Camerabox Info",
						Desc:     "\n Choose a Facing \n" + createKeyValuePairs(chromeos.Camerabox_Facing_name),
						Required: true,
					}
				} else {
					input = &Input{
						Key:      "Cable (y/n)",
						Desc:     "\n Wrong Input!!\nDo you want to enter a Cable?\n",
						Required: true,
					}
				}
			case "Cable":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 4 {
					input = &Input{
						Key:      "Cable",
						Desc:     "\nWrong Input!!\n\n Choose a Cable \n" + createKeyValuePairs(chromeos.CableType_name),
						Required: true,
					}
					break
				}
				cable := &chromeos.Cable{
					Type: toCableType(int32(i)),
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Cable =
					append(machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetCable(), cable)
				input = &Input{
					Key:      "Cable (y/n)",
					Desc:     "\nDo you want to enter one more Cable?\n",
					Required: true,
				}
			// enum CameraBox Info
			case "Camerabox Info":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 2 {
					input = &Input{
						Key:      "Camerabox Info",
						Desc:     "\nWrong Input!!\n\n Choose a Facing \n" + createKeyValuePairs(chromeos.Camerabox_Facing_name),
						Required: true,
					}
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().CameraboxInfo = &chromeos.Camerabox{
					Facing: toFacing(int32(i)),
				}
				input = &Input{
					Key:      "MachineID (y/n)",
					Desc:     "\nDo you want to enter a MachineID?\n",
					Required: true,
				}
			// ChromeOSServerLSE
			case "Vlan":
				machinelse.GetChromeosMachineLse().GetServer().SupportedRestrictedVlan = value
				input = &Input{
					Key:      "MachineID (y/n)",
					Desc:     "\nDo you want to enter a MachineID?\n",
					Required: true,
				}
			// repeated Machines
			case "MachineID (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					if machinelse.GetMachines() == nil {
						machinelse.Machines = make([]string, 0, 0)
					}
					input = &Input{
						Key:      "MachineID",
						Required: false,
					}
				} else if value == "n" {
					input = nil
				} else {
					input = &Input{
						Key:      "MachineID (y/n)",
						Desc:     "\n Wrong Input!!\nDo you want to enter a MachineID?\n",
						Required: true,
					}
				}
			case "MachineID":
				machinelse.Machines = append(machinelse.GetMachines(), value)
				input = &Input{
					Key:      "MachineID (y/n)",
					Desc:     "\nDo you want to enter one more MachineID?\n",
					Required: true,
				}
			}
			break
		}
	}
}

func createKeyValuePairs(m map[int32]string) string {
	keys := make([]int32, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	var s string
	for _, k := range keys {
		s = fmt.Sprintf("%s%d=\"%s\"\n", s, k, m[k])
	}
	return s
}

func toLab(input int32) fleet.Lab {
	switch input {
	case 1:
		return fleet.Lab_LAB_CHROME_ATLANTA
	case 2:
		return fleet.Lab_LAB_CHROMEOS_SANTIEM
	case 3:
		return fleet.Lab_LAB_CHROMEOS_DESTINY
	case 4:
		return fleet.Lab_LAB_CHROMEOS_PROMETHEUS
	case 5:
		return fleet.Lab_LAB_CHROMEOS_ATLANTIS
	case 6:
		return fleet.Lab_LAB_CHROMEOS_LINDAVISTA
	case 7:
		return fleet.Lab_LAB_DATACENTER_ATL97
	case 8:
		return fleet.Lab_LAB_DATACENTER_IAD97
	case 9:
		return fleet.Lab_LAB_DATACENTER_MTV96
	case 10:
		return fleet.Lab_LAB_DATACENTER_MTV97
	case 11:
		return fleet.Lab_LAB_DATACENTER_FUCHSIA
	default:
		return fleet.Lab_LAB_UNSPECIFIED
	}
}

func toChameleonType(input int32) chromeos.ChameleonType {
	switch input {
	case 1:
		return chromeos.ChameleonType_CHAMELEON_TYPE_BT_HID
	case 2:
		return chromeos.ChameleonType_CHAMELEON_TYPE_DP
	case 3:
		return chromeos.ChameleonType_CHAMELEON_TYPE_DP_HDMI
	case 4:
		return chromeos.ChameleonType_CHAMELEON_TYPE_VGA
	case 5:
		return chromeos.ChameleonType_CHAMELEON_TYPE_HDMI
	case 6:
		return chromeos.ChameleonType_CHAMELEON_TYPE_BT_BLE_HID
	case 7:
		return chromeos.ChameleonType_CHAMELEON_TYPE_BT_A2DP_SINK
	case 8:
		return chromeos.ChameleonType_CHAMELEON_TYPE_BT_PEER
	default:
		return chromeos.ChameleonType_CHAMELEON_TYPE_INVALID
	}
}

func toCameraType(input int32) chromeos.CameraType {
	switch input {
	case 1:
		return chromeos.CameraType_CAMERA_HUDDLY
	case 2:
		return chromeos.CameraType_CAMERA_PTZPRO2
	default:
		return chromeos.CameraType_CAMERA_INVALID
	}
}

func toAntennaConnection(input int32) chromeos.Wifi_AntennaConnection {
	switch input {
	case 1:
		return chromeos.Wifi_CONN_CONDUCTIVE
	case 2:
		return chromeos.Wifi_CONN_OTA
	default:
		return chromeos.Wifi_CONN_UNKNOWN
	}
}

func toRouter(input int32) chromeos.Wifi_Router {
	switch input {
	case 1:
		return chromeos.Wifi_ROUTER_802_11AX
	default:
		return chromeos.Wifi_ROUTER_UNSPECIFIED
	}
}

func toCableType(input int32) chromeos.CableType {
	switch input {
	case 1:
		return chromeos.CableType_CABLE_AUDIOJACK
	case 2:
		return chromeos.CableType_CABLE_USBAUDIO
	case 3:
		return chromeos.CableType_CABLE_USBPRINTING
	case 4:
		return chromeos.CableType_CABLE_HDMIAUDIO
	default:
		return chromeos.CableType_CABLE_INVALID
	}
}

func toFacing(input int32) chromeos.Camerabox_Facing {
	switch input {
	case 1:
		return chromeos.Camerabox_FACING_BACK
	case 2:
		return chromeos.Camerabox_FACING_FRONT
	default:
		return chromeos.Camerabox_FACING_UNKNOWN
	}
}

// ParseJsonFile parses json input from the user provided file.
func ParseJsonFile(jsonFile string, pm proto.Message) error {
	rawText, err := ioutil.ReadFile(jsonFile)
	if err != nil {
		return errors.Annotate(err, "parse json file").Err()
	}
	err = jsonpb.Unmarshal(strings.NewReader(string(rawText)), pm)
	return err
}

// GetNextPage gets user input for to get next page of items
func GetNextPage(pageToken string) (bool, error) {
	if pageToken == "" {
		fmt.Println("End of list.")
		return false, nil
	}
	fmt.Println("Press Enter to get next page of items.")
	b := bufio.NewReaderSize(os.Stdin, 1)
	input, err := b.ReadByte()
	if err != nil {
		return false, errors.Annotate(err, "Error in getting input").Err()
	}
	// Ctrl-C
	if input == 3 {
		fmt.Println("Exiting...")
		return false, nil
	}
	return true, nil
}
