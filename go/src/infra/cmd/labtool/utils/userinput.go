// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"bufio"
	"fmt"
	"io/ioutil"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	fleet "infra/unifiedfleet/api/v1/proto"
	chromeos "infra/unifiedfleet/api/v1/proto/chromeos/lab"
)

// Interactive mode messages for user input
const (
	NameFormat              string = "Name must contain only 4-63 characters, ASCII letters, numbers and special characters -._:"
	InputDetails            string = "Please enter the details: "
	RequiredField           string = "is a required field. It cannot be blank/empty."
	WrongInput              string = "\n  WRONG INPUT!!\n"
	ChooseOption            string = "\n Choose an option\n"
	OptionToEnter           string = "\nDo you want to enter a "
	OptionToEnterMore       string = "\nDo you want to enter one more "
	ChooseLab               string = "\n Choose a Lab\n"
	ChooseChameleonType     string = "\n Choose a ChameleonType \n"
	ChooseCameraType        string = "\n Choose a CameraType \n"
	ChooseAntennaConnection string = "\n Choose an AntennaConnection \n"
	ChooseRouter            string = "\n Choose a Router \n"
	ChooseCableType         string = "\n Choose a Cable \n"
	ChooseCameraboxFacing   string = "\n Choose a Facing for CameraBox \n"
	ChoosePeripheralType    string = "\n Choose a PeripheralType \n"
	ChooseVirtualType       string = "\n Choose a VirtualType \n"
	BroswerOrOSLab          string = "1=\"Browser Lab\"\n2=\"OS Lab\"\n"
	DutOrServer             string = "1=\"DUT\"\n2=\"Server\"\n"
)

var nameRegex = regexp.MustCompile(`^[a-zA-Z0-9-_:.]{4,63}$`)

// Input deatils for the input variable
//
// Key - input variable name
// Desc - description of the variable
// Required - if the variable is a required field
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
func GetSwitchInteractiveInput(s *fleet.Switch) {
	input := &Input{
		Key:      "Name",
		Desc:     NameFormat,
		Required: true,
	}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println(InputDetails)
	for input != nil {
		if input.Desc != "" {
			fmt.Println(input.Desc)
		}
		fmt.Print(input.Key, ": ")
		for scanner.Scan() {
			value := scanner.Text()
			if value == "" && input.Required {
				fmt.Println(input.Key, RequiredField)
				fmt.Print(input.Key, ": ")
				continue
			}

			switch input.Key {
			case "Name":
				if !nameRegex.MatchString(value) {
					break
				}
				s.Name = value
				input = &Input{
					Key: "CapacityPort",
				}
			case "CapacityPort":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "CapacityPort",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					s.CapacityPort = int32(i)
				}
				input = nil
			}
			break
		}
	}
}

// GetMachineInteractiveInput get Machine input in interactive mode
func GetMachineInteractiveInput(machine *fleet.Machine) {
	input := &Input{
		Key:      "Name",
		Desc:     NameFormat,
		Required: true,
	}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println(InputDetails)
	for input != nil {
		if input.Desc != "" {
			fmt.Println(input.Desc)
		}
		fmt.Print(input.Key, ": ")
		for scanner.Scan() {
			value := scanner.Text()
			if value == "" && input.Required {
				fmt.Println(input.Key, RequiredField)
				fmt.Print(input.Key, ": ")
				continue
			}

			switch input.Key {
			case "Name":
				if !nameRegex.MatchString(value) {
					break
				}
				machine.Name = value
				input = &Input{
					Key:  "Lab",
					Desc: fmt.Sprintf("%s%s", ChooseLab, createKeyValuePairs(fleet.Lab_name)),
				}
			case "Lab":
				if value == "" {
					value = "0"
				}
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 12 {
					input = &Input{
						Key:  "Lab",
						Desc: fmt.Sprintf("%s%s%s", WrongInput, ChooseLab, createKeyValuePairs(fleet.Lab_name)),
					}
					break
				}
				machine.Location = &fleet.Location{
					Lab: toLab(int32(i)),
				}
				if machine.Location.Lab == fleet.Lab_LAB_UNSPECIFIED {
					input = &Input{
						Key:      "Browser/OS LAB",
						Desc:     fmt.Sprintf("%s%s", ChooseLab, BroswerOrOSLab),
						Required: true,
					}
				} else if i >= 7 && i <= 11 {
					// Chorome Browser lab
					input = &Input{
						Key: "Rack Number",
					}
					machine.Device = &fleet.Machine_ChromeBrowserMachine{
						ChromeBrowserMachine: &fleet.ChromeBrowserMachine{},
					}
				} else {
					// ChromeOS lab
					input = &Input{
						Key: "Aisle",
					}
					machine.Device = &fleet.Machine_ChromeosMachine{
						ChromeosMachine: &fleet.ChromeOSMachine{},
					}
				}
			case "Browser/OS LAB":
				if value == "1" {
					input = &Input{
						Key: "Rack Number",
					}
					machine.Device = &fleet.Machine_ChromeBrowserMachine{
						ChromeBrowserMachine: &fleet.ChromeBrowserMachine{},
					}
				} else if value == "2" {
					input = &Input{
						Key: "Aisle",
					}
					machine.Device = &fleet.Machine_ChromeosMachine{
						ChromeosMachine: &fleet.ChromeOSMachine{},
					}
				} else {
					input = &Input{
						Key:      "Browser/OS LAB",
						Desc:     fmt.Sprintf("%s%s%s", WrongInput, ChooseLab, BroswerOrOSLab),
						Required: true,
					}
				}
			case "Aisle":
				machine.Location.Aisle = value
				input = &Input{
					Key: "Row",
				}
			case "Row":
				machine.Location.Row = value
				input = &Input{
					Key: "Rack",
				}
			case "Rack":
				machine.Location.Rack = value
				input = &Input{
					Key: "Shelf",
				}
			case "Shelf":
				machine.Location.Shelf = value
				input = &Input{
					Key: "Position",
				}
			case "Position":
				machine.Location.Position = value
				input = &Input{
					Key: "Realm",
				}
			case "Rack Number":
				machine.Location.RackNumber = value
				input = &Input{
					Key: "DisplayName",
				}
			case "DisplayName":
				machine.GetChromeBrowserMachine().DisplayName = value
				input = &Input{
					Key: "ChromePlatform",
				}
			case "ChromePlatform":
				machine.GetChromeBrowserMachine().ChromePlatform = value
				input = &Input{
					Key: "Nic",
				}
			case "Nic":
				machine.GetChromeBrowserMachine().Nic = value
				input = &Input{
					Key: "KVM",
				}
			case "KVM":
				machine.GetChromeBrowserMachine().KvmInterface = &fleet.KVMInterface{}
				machine.GetChromeBrowserMachine().KvmInterface.Kvm = value
				if value != "" {
					input = &Input{
						Key: "KVM Port",
					}
				} else {
					input = &Input{
						Key: "RPM",
					}
				}
			case "KVM Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "KVM Port",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					machine.GetChromeBrowserMachine().KvmInterface.Port = int32(i)
				}
				input = &Input{
					Key: "RPM",
				}
			case "RPM":
				machine.GetChromeBrowserMachine().RpmInterface = &fleet.RPMInterface{}
				machine.GetChromeBrowserMachine().RpmInterface.Rpm = value
				if value != "" {
					input = &Input{
						Key: "RPM Port",
					}
				} else {
					input = &Input{
						Key: "Switch",
					}
				}
			case "RPM Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "RPM Port",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					machine.GetChromeBrowserMachine().RpmInterface.Port = int32(i)
				}
				input = &Input{
					Key: "Switch",
				}
			case "Switch":
				machine.GetChromeBrowserMachine().NetworkDeviceInterface = &fleet.SwitchInterface{}
				machine.GetChromeBrowserMachine().NetworkDeviceInterface.Switch = value
				if value != "" {
					input = &Input{
						Key: "Switch Port",
					}
				} else {
					input = &Input{
						Key: "Drac",
					}
				}
			case "Switch Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "Switch Port",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					machine.GetChromeBrowserMachine().NetworkDeviceInterface.Port = int32(i)
				}
				input = &Input{
					Key: "Drac",
				}
			case "Drac":
				machine.GetChromeBrowserMachine().Drac = value
				input = &Input{
					Key: "DeploymentTicket",
				}
			case "DeploymentTicket":
				machine.GetChromeBrowserMachine().DeploymentTicket = value
				input = &Input{
					Key: "Description",
				}
			case "Description":
				machine.GetChromeBrowserMachine().Description = value
				input = &Input{
					Key: "Realm",
				}
			case "Realm":
				machine.Realm = value
				input = nil
			}
			break
		}
	}
}

// GetMachinelseInteractiveInput get MachineLSE input in interactive mode
func GetMachinelseInteractiveInput(machinelse *fleet.MachineLSE) {
	input := &Input{
		Key:      "Name",
		Desc:     NameFormat,
		Required: true,
	}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println(InputDetails)
	for input != nil {
		if input.Desc != "" {
			fmt.Println(input.Desc)
		}
		fmt.Print(input.Key, ": ")
		for scanner.Scan() {
			value := scanner.Text()
			if value == "" && input.Required {
				fmt.Println(input.Key, RequiredField)
				fmt.Print(input.Key, ": ")
				continue
			}

			switch input.Key {
			// MachineLSE
			case "Name":
				if !nameRegex.MatchString(value) {
					break
				}
				machinelse.Name = value
				input = &Input{
					Key: "MachineLSEPrototype",
				}
			case "MachineLSEPrototype":
				machinelse.MachineLsePrototype = value
				input = &Input{
					Key: "Hostname",
				}
			case "Hostname":
				machinelse.Hostname = value
				input = &Input{
					Key:      "Browser/OS LAB",
					Desc:     fmt.Sprintf("%s%s", ChooseLab, BroswerOrOSLab),
					Required: true,
				}
			case "Browser/OS LAB":
				if value == "1" {
					input = &Input{
						Key:      "VM (y/n)",
						Desc:     fmt.Sprintf("%sVM?", OptionToEnter),
						Required: true,
					}
					machinelse.Lse = &fleet.MachineLSE_ChromeBrowserMachineLse{
						ChromeBrowserMachineLse: &fleet.ChromeBrowserMachineLSE{},
					}
				} else if value == "2" {
					input = &Input{
						Key:      "DUT or Server",
						Desc:     fmt.Sprintf("%s%s", ChooseOption, DutOrServer),
						Required: true,
					}
					machinelse.Lse = &fleet.MachineLSE_ChromeosMachineLse{
						ChromeosMachineLse: &fleet.ChromeOSMachineLSE{},
					}
				} else {
					input = &Input{
						Key:      "Browser/OS LAB",
						Desc:     fmt.Sprintf("%s%s%s", WrongInput, ChooseLab, BroswerOrOSLab),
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
						Key: "VM Name",
					}
				} else if value == "n" {
					input = &Input{
						Key:      "MachineID (y/n)",
						Desc:     fmt.Sprintf("%sMachineID?", OptionToEnter),
						Required: true,
					}
				} else {
					input = &Input{
						Key:      "VM (y/n)",
						Desc:     fmt.Sprintf("%s%sVM?", WrongInput, OptionToEnter),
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
					Key: "VM OS Version",
				}
			case "VM OS Version":
				vms := machinelse.GetChromeBrowserMachineLse().GetVms()
				vm := vms[len(vms)-1]
				vm.OsVersion = &fleet.OSVersion{
					Value: value,
				}
				input = &Input{
					Key: "VM OS Description",
				}
			case "VM OS Description":
				vms := machinelse.GetChromeBrowserMachineLse().GetVms()
				vm := vms[len(vms)-1]
				vm.GetOsVersion().Description = value
				input = &Input{
					Key: "VM Mac Address",
				}
			case "VM Mac Address":
				vms := machinelse.GetChromeBrowserMachineLse().GetVms()
				vm := vms[len(vms)-1]
				vm.MacAddress = value
				input = &Input{
					Key: "VM Hostname",
				}
			case "VM Hostname":
				vms := machinelse.GetChromeBrowserMachineLse().GetVms()
				vm := vms[len(vms)-1]
				vm.Hostname = value
				input = &Input{
					Key:      "VM (y/n)",
					Desc:     fmt.Sprintf("%sVM?", OptionToEnterMore),
					Required: true,
				}
			// ChromeOSMachineLSE
			case "DUT or Server":
				if value == "1" {
					input = &Input{
						Key: "RPM",
					}
					machinelse.GetChromeosMachineLse().ChromeosLse = &fleet.ChromeOSMachineLSE_Dut{
						Dut: &fleet.ChromeOSDeviceLSE{},
					}
				} else if value == "2" {
					input = &Input{
						Key: "Vlan",
					}
					machinelse.GetChromeosMachineLse().ChromeosLse = &fleet.ChromeOSMachineLSE_Server{
						Server: &fleet.ChromeOSServerLSE{},
					}
				} else {
					input = &Input{
						Key:      "DUT or Server",
						Desc:     fmt.Sprintf("%s%s%s", WrongInput, ChooseOption, DutOrServer),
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
						Key: "RPM Port",
					}
				} else {
					input = &Input{
						Key: "Switch",
					}
				}
			case "RPM Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "RPM Port",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					machinelse.GetChromeosMachineLse().GetDut().GetRpmInterface().Port = int32(i)
				}
				input = &Input{
					Key: "Switch",
				}
			// SwitchInterface
			case "Switch":
				machinelse.GetChromeosMachineLse().GetDut().NetworkDeviceInterface = &fleet.SwitchInterface{
					Switch: value,
				}
				if value != "" {
					input = &Input{
						Key: "Switch Port",
					}
				} else {
					input = &Input{
						Key:      "DUT Config (y/n)",
						Desc:     fmt.Sprintf("%sDUT Config info?", OptionToEnter),
						Required: true,
					}
				}
			case "Switch Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "Switch Port",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					machinelse.GetChromeosMachineLse().GetDut().GetNetworkDeviceInterface().Port = int32(i)
				}
				input = &Input{
					Key:      "DUT Config (y/n)",
					Desc:     fmt.Sprintf("%sDUT Config info?", OptionToEnter),
					Required: true,
				}
			// DeviceUnderTest
			case "DUT Config (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					input = &Input{
						Key: "DUT Hostname",
					}
				} else if value == "n" {
					input = &Input{
						Key:      "MachineID (y/n)",
						Desc:     fmt.Sprintf("%sMachineID?", OptionToEnter),
						Required: true,
					}
				} else {
					input = &Input{
						Key:      "DUT Config (y/n)",
						Desc:     fmt.Sprintf("%s%sDUT Config info?", WrongInput, OptionToEnter),
						Required: true,
					}
				}
			case "DUT Hostname":
				machinelse.GetChromeosMachineLse().GetDut().Config = &chromeos.DeviceUnderTest{
					Hostname: value,
				}
				input = &Input{
					Key: "Servo Hostname",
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
					Key: "Servo Port",
				}
			case "Servo Port":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "Servo Port",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetServo().ServoPort = int32(i)
				}
				input = &Input{
					Key: "Servo Serial",
				}
			case "Servo Serial":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetServo().ServoSerial = value
				input = &Input{
					Key: "Servo Type",
				}
			case "Servo Type":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetServo().ServoType = value
				input = &Input{
					Key:      "Pools (y/n)",
					Desc:     fmt.Sprintf("%sPool?", OptionToEnter),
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
						Key: "Pools",
					}
				} else if value == "n" {
					input = &Input{
						Key:      "ACS Lab (y/n)",
						Desc:     fmt.Sprintf("%sACS lab info?", OptionToEnter),
						Required: true,
					}
				} else {
					input = &Input{
						Key:      "Pools (y/n)",
						Desc:     fmt.Sprintf("%s%sPool?", WrongInput, OptionToEnter),
						Required: true,
					}
				}
			case "Pools":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().Pools = append(machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPools(), value)
				input = &Input{
					Key:      "Pools (y/n)",
					Desc:     fmt.Sprintf("%sPool?", OptionToEnterMore),
					Required: true,
				}
			case "ACS Lab (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					input = &Input{
						Key:      "Chameleon Peripherals (y/n)",
						Desc:     fmt.Sprintf("%sChameleon Peripheral?", OptionToEnter),
						Required: true,
					}
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Chameleon = &chromeos.Chameleon{}
				} else if value == "n" {
					input = &Input{
						Key:      "MachineID (y/n)",
						Desc:     fmt.Sprintf("%sMachineID?", OptionToEnter),
						Required: true,
					}
				} else {
					input = &Input{
						Key:      "ACS Lab (y/n)",
						Desc:     fmt.Sprintf("%s%sACS lab info?", WrongInput, OptionToEnter),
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
						Desc:     fmt.Sprintf("%s%s", ChooseChameleonType, createKeyValuePairs(chromeos.ChameleonType_name)),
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
						Desc:     fmt.Sprintf("%s%sChameleon Peripheral?", WrongInput, OptionToEnter),
						Required: true,
					}
				}
			case "Chameleon Peripheral":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 8 {
					input = &Input{
						Key:      "Chameleon Peripheral",
						Desc:     fmt.Sprintf("%s%s%s", WrongInput, ChooseChameleonType, createKeyValuePairs(chromeos.ChameleonType_name)),
						Required: true,
					}
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().ChameleonPeripherals =
					append(machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().GetChameleonPeripherals(), toChameleonType(int32(i)))
				input = &Input{
					Key:      "Chameleon Peripherals (y/n)",
					Desc:     fmt.Sprintf("%sChameleon Peripheral?", OptionToEnterMore),
					Required: true,
				}
			// bool Audio Board
			case "Audio Board (y/n)":
				input = &Input{
					Key:      "Camera (y/n)",
					Desc:     fmt.Sprintf("%sCamera?", OptionToEnter),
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
						Desc:     fmt.Sprintf("%s", WrongInput),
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
						Desc:     fmt.Sprintf("%s%s", ChooseCameraType, createKeyValuePairs(chromeos.CameraType_name)),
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
						Desc:     fmt.Sprintf("%s%sCamera?", WrongInput, OptionToEnter),
						Required: true,
					}
				}
			case "Camera":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 2 {
					input = &Input{
						Key:      "Camera",
						Desc:     fmt.Sprintf("%s%s%s", WrongInput, ChooseCameraType, createKeyValuePairs(chromeos.CameraType_name)),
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
					Desc:     fmt.Sprintf("%sCamera?", OptionToEnterMore),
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
						Desc:     fmt.Sprintf("%s", WrongInput),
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
						Desc:     fmt.Sprintf("%s", WrongInput),
						Required: true,
					}
				}
			// bool Wificell
			case "Wificell (y/n)":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Wifi = &chromeos.Wifi{
					Wificell: false,
				}
				input = &Input{
					Key:  "AntennaConnection",
					Desc: fmt.Sprintf("%s%s", ChooseAntennaConnection, createKeyValuePairs(chromeos.Wifi_AntennaConnection_name)),
				}
				value = strings.ToLower(value)
				if value == "y" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetWifi().Wificell = true
				} else if value != "n" {
					input = &Input{
						Key:      "Wificell (y/n)",
						Desc:     fmt.Sprintf("%s", WrongInput),
						Required: true,
					}
				}
			// enum AntennaConnection
			case "AntennaConnection":
				if value == "" {
					value = "0"
				}
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 2 {
					input = &Input{
						Key:  "AntennaConnection",
						Desc: fmt.Sprintf("%s%s%s", WrongInput, ChooseAntennaConnection, createKeyValuePairs(chromeos.Wifi_AntennaConnection_name)),
					}
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetWifi().AntennaConn = toAntennaConnection(int32(i))
				input = &Input{
					Key:  "Router",
					Desc: fmt.Sprintf("%s%s", ChooseRouter, createKeyValuePairs(chromeos.Wifi_Router_name)),
				}
			// enum Router
			case "Router":
				if value == "" {
					value = "0"
				}
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 2 {
					input = &Input{
						Key:  "Router",
						Desc: fmt.Sprintf("%s%s%s", WrongInput, ChooseRouter, createKeyValuePairs(chromeos.Wifi_Router_name)),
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
					Key: "Carrier",
				}
				value = strings.ToLower(value)
				if value == "y" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetTouch().Mimo = true
				} else if value != "n" {
					input = &Input{
						Key:      "Touch Mimo (y/n)",
						Desc:     fmt.Sprintf("%s", WrongInput),
						Required: true,
					}
				}
			case "Carrier":
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Carrier = value
				input = &Input{
					Key: "Camerabox (y/n)",
				}
			// bool CameraBox
			case "Camerabox (y/n)":
				input = &Input{
					Key: "Chaos (y/n)",
				}
				value = strings.ToLower(value)
				if value == "y" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Camerabox = true
				} else if value == "n" {
					machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Camerabox = false
				} else {
					input = &Input{
						Key:      "Camerabox (y/n)",
						Desc:     fmt.Sprintf("%s", WrongInput),
						Required: true,
					}
				}
			// bool chaos
			case "Chaos (y/n)":
				input = &Input{
					Key:      "Cable (y/n)",
					Desc:     fmt.Sprintf("%sCable?", OptionToEnter),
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
						Desc:     fmt.Sprintf("%s", WrongInput),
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
						Desc:     fmt.Sprintf("%s%s", ChooseCableType, createKeyValuePairs(chromeos.CableType_name)),
						Required: true,
					}
				} else if value == "n" {
					input = &Input{
						Key:  "Camerabox Info",
						Desc: fmt.Sprintf("%s%s", ChooseCameraboxFacing, createKeyValuePairs(chromeos.Camerabox_Facing_name)),
					}
				} else {
					input = &Input{
						Key:      "Cable (y/n)",
						Desc:     fmt.Sprintf("%s%sCable?", WrongInput, OptionToEnter),
						Required: true,
					}
				}
			case "Cable":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 4 {
					input = &Input{
						Key:      "Cable",
						Desc:     fmt.Sprintf("%s%s%s", WrongInput, ChooseCableType, createKeyValuePairs(chromeos.CableType_name)),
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
					Desc:     fmt.Sprintf("%sCable?", OptionToEnterMore),
					Required: true,
				}
			// enum CameraBox Info
			case "Camerabox Info":
				if value == "" {
					value = "0"
				}
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 2 {
					input = &Input{
						Key:  "Camerabox Info",
						Desc: fmt.Sprintf("%s%s%s", WrongInput, ChooseCameraboxFacing, createKeyValuePairs(chromeos.Camerabox_Facing_name)),
					}
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().CameraboxInfo = &chromeos.Camerabox{
					Facing: toFacing(int32(i)),
				}
				input = &Input{
					Key:      "MachineID (y/n)",
					Desc:     fmt.Sprintf("%sMachineID?", OptionToEnter),
					Required: true,
				}
			// ChromeOSServerLSE
			case "Vlan":
				machinelse.GetChromeosMachineLse().GetServer().SupportedRestrictedVlan = value
				input = &Input{
					Key:      "MachineID (y/n)",
					Desc:     fmt.Sprintf("%sMachineID?", OptionToEnter),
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
						Key: "MachineID",
					}
				} else if value == "n" {
					input = nil
				} else {
					input = &Input{
						Key:      "MachineID (y/n)",
						Desc:     fmt.Sprintf("%s%sMachineID?", WrongInput, OptionToEnter),
						Required: true,
					}
				}
			case "MachineID":
				machinelse.Machines = append(machinelse.GetMachines(), value)
				input = &Input{
					Key:      "MachineID (y/n)",
					Desc:     fmt.Sprintf("%sMachineID?", OptionToEnterMore),
					Required: true,
				}
			}
			break
		}
	}
}

// GetMachinelsePrototypeInteractiveInput get MachineLSEPrototype input in interactive mode
func GetMachinelsePrototypeInteractiveInput(mlseprototype *fleet.MachineLSEPrototype) {
	input := &Input{
		Key:      "Name",
		Desc:     NameFormat,
		Required: true,
	}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println(InputDetails)
	for input != nil {
		if input.Desc != "" {
			fmt.Println(input.Desc)
		}
		fmt.Print(input.Key, ": ")
		for scanner.Scan() {
			value := scanner.Text()
			if value == "" && input.Required {
				fmt.Println(input.Key, RequiredField)
				fmt.Print(input.Key, ": ")
				continue
			}

			switch input.Key {
			// MachineLSE
			case "Name":
				if !nameRegex.MatchString(value) {
					break
				}
				mlseprototype.Name = value
				input = &Input{
					Key:  "PeripheralRequirement (y/n)",
					Desc: fmt.Sprintf("%sPeripheralRequirement?", OptionToEnter),
				}
			// repeated PeripheralRequirements
			case "PeripheralRequirement (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					if mlseprototype.GetPeripheralRequirements() == nil {
						mlseprototype.PeripheralRequirements = make([]*fleet.PeripheralRequirement, 0, 0)
					}
					input = &Input{
						Key:  "PeripheralType",
						Desc: fmt.Sprintf("%s%s", ChoosePeripheralType, createKeyValuePairs(fleet.PeripheralType_name)),
					}
				} else if value == "n" {
					input = &Input{
						Key:  "OccupiedCapacityRu",
						Desc: "Rack Unit capacity of this setup",
					}
				} else {
					input = &Input{
						Key:      "PeripheralRequirement (y/n)",
						Desc:     fmt.Sprintf("%s%sPeripheralRequirement?", WrongInput, OptionToEnter),
						Required: true,
					}
				}
			// enum PeripheralType
			case "PeripheralType":
				if value == "" {
					value = "0"
				}
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 8 {
					input = &Input{
						Key:  "PeripheralType",
						Desc: fmt.Sprintf("%s%s%s", WrongInput, ChoosePeripheralType, createKeyValuePairs(fleet.PeripheralType_name)),
					}
					break
				}
				pr := &fleet.PeripheralRequirement{
					PeripheralType: toPeripheralType(int32(i)),
				}
				mlseprototype.PeripheralRequirements = append(mlseprototype.GetPeripheralRequirements(), pr)
				input = &Input{
					Key:  "Minimum Peripherals",
					Desc: "The minimum/maximum number of the peripherals that is needed by a LSE, e.g. A test needs 1-3 bluetooth bt peers to be set up.",
				}
			case "Minimum Peripherals":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "Minimum Peripherals",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					prs := mlseprototype.GetPeripheralRequirements()
					pr := prs[len(prs)-1]
					pr.Min = int32(i)
				}
				input = &Input{
					Key: "Maximum Peripherals",
				}
			case "Maximum Peripherals":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "Maximum Peripherals",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					prs := mlseprototype.GetPeripheralRequirements()
					pr := prs[len(prs)-1]
					pr.Max = int32(i)
				}
				input = &Input{
					Key:      "PeripheralRequirement (y/n)",
					Desc:     fmt.Sprintf("%sPeripheralRequirement?", OptionToEnterMore),
					Required: true,
				}
			case "OccupiedCapacityRu":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "OccupiedCapacityRu",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					mlseprototype.OccupiedCapacityRu = int32(i)
				}
				input = &Input{
					Key:      "VirtualRequirement (y/n)",
					Desc:     fmt.Sprintf("%sVirtualRequirement?", OptionToEnter),
					Required: true,
				}
			// repeated VirtualRequirements
			case "VirtualRequirement (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					if mlseprototype.GetVirtualRequirements() == nil {
						mlseprototype.VirtualRequirements = make([]*fleet.VirtualRequirement, 0, 0)
					}
					input = &Input{
						Key:  "VirtualType",
						Desc: fmt.Sprintf("%s%s", ChooseVirtualType, createKeyValuePairs(fleet.VirtualType_name)),
					}
				} else if value == "n" {
					input = nil
				} else {
					input = &Input{
						Key:      "VirtualRequirement (y/n)",
						Desc:     fmt.Sprintf("%s%sVirtualRequirement?", WrongInput, OptionToEnter),
						Required: true,
					}
				}
			// enum VirtualType
			case "VirtualType":
				if value == "" {
					value = "0"
				}
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || i > 1 {
					input = &Input{
						Key:  "VirtualType",
						Desc: fmt.Sprintf("%s%s%s", WrongInput, ChooseVirtualType, createKeyValuePairs(fleet.VirtualType_name)),
					}
					break
				}
				pr := &fleet.VirtualRequirement{
					VirtualType: toVirtualType(int32(i)),
				}
				mlseprototype.VirtualRequirements = append(mlseprototype.GetVirtualRequirements(), pr)
				input = &Input{
					Key:  "Minimum Virtuals",
					Desc: "The minimum/maximum number of the vms that can be setup.",
				}
			case "Minimum Virtuals":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "Minimum Virtuals",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					prs := mlseprototype.GetVirtualRequirements()
					pr := prs[len(prs)-1]
					pr.Min = int32(i)
				}
				input = &Input{
					Key: "Maximum Virtuals",
				}
			case "Maximum Virtuals":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil {
						input = &Input{
							Key:  "Maximum Virtuals",
							Desc: fmt.Sprintf("%s", WrongInput),
						}
						break
					}
					prs := mlseprototype.GetVirtualRequirements()
					pr := prs[len(prs)-1]
					pr.Max = int32(i)
				}
				input = &Input{
					Key:      "VirtualRequirement (y/n)",
					Desc:     fmt.Sprintf("%sVirtualRequirement?", OptionToEnterMore),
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

func toPeripheralType(input int32) fleet.PeripheralType {
	switch input {
	case 1:
		return fleet.PeripheralType_PERIPHERAL_TYPE_SERVO
	case 2:
		return fleet.PeripheralType_PERIPHERAL_TYPE_LABSTATION
	case 3:
		return fleet.PeripheralType_PERIPHERAL_TYPE_RPM
	case 4:
		return fleet.PeripheralType_PERIPHERAL_TYPE_KVM
	case 5:
		return fleet.PeripheralType_PERIPHERAL_TYPE_SWITCH
	case 6:
		return fleet.PeripheralType_PERIPHERAL_TYPE_BLUETOOTH_BTPEERS
	case 7:
		return fleet.PeripheralType_PERIPHERAL_TYPE_WIFICELL
	case 8:
		return fleet.PeripheralType_PERIPHERAL_TYPE_CAMERA
	default:
		return fleet.PeripheralType_PERIPHERAL_TYPE_UNSPECIFIED
	}
}

func toVirtualType(input int32) fleet.VirtualType {
	switch input {
	case 1:
		return fleet.VirtualType_VIRTUAL_TYPE_VM
	default:
		return fleet.VirtualType_VIRTUAL_TYPE_UNSPECIFIED
	}
}

// ParseJSONFile parses json input from the user provided file.
func ParseJSONFile(jsonFile string, pm proto.Message) error {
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
