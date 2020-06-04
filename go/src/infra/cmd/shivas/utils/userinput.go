// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"bufio"
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"github.com/google/uuid"
	"go.chromium.org/luci/common/errors"
	fleet "infra/unifiedfleet/api/v1/proto"
	chromeos "infra/unifiedfleet/api/v1/proto/chromeos/lab"
	UfleetAPI "infra/unifiedfleet/api/v1/rpc"
	UfleetUtil "infra/unifiedfleet/app/util"
)

// Interactive mode messages for user input
const (
	NameFormat                string = "Name must contain only 4-63 characters, ASCII letters, numbers and special characters -._:"
	InputDetails              string = "Please enter the details: "
	RequiredField             string = "is a required field. It cannot be blank/empty."
	WrongInput                string = "\n  WRONG INPUT!!\n"
	ChooseOption              string = "\n Choose an option\n"
	OptionToEnter             string = "\nDo you want to enter a "
	OptionToEnterMore         string = "\nDo you want to enter one more "
	ChooseLab                 string = "\n Choose a Lab\n"
	ChooseChromePlatform      string = "\n Choose a ChromePlatform\n"
	ChooseMachineLSEPrototype string = "\n Choose a MachineLSE Prototype\n"
	ChooseChameleonType       string = "\n Choose a ChameleonType \n"
	ChooseCameraType          string = "\n Choose a CameraType \n"
	ChooseAntennaConnection   string = "\n Choose an AntennaConnection \n"
	ChooseRouter              string = "\n Choose a Router \n"
	ChooseCableType           string = "\n Choose a Cable \n"
	ChooseCameraboxFacing     string = "\n Choose a Facing for CameraBox \n"
	BroswerOrOSLab            string = "1=\"Browser Lab\"\n2=\"OS Lab\"\n"
	BrowserOrATLOrACSLab      string = "1=\"Browser Lab\"\n2=\"ATL Lab\"\n3=\"ACS Lab\"\n"
	DutOrServer               string = "1=\"DUT\"\n2=\"Server\"\n"
	DoesNotExist              string = " doesnt not exist in the system. Please check and enter again."
	AlreadyExists             string = " already exists in the system. Please check and enter again."
	ATL                       string = "ATL"
	ACS                       string = "ACS"
	Browser                   string = "Browser"
	Unknown                   string = "Unknown"
	maxPageSize               int32  = 1000
	// UUIDPrefix is the prefix we used to identify the system generated ID.
	UUIDPrefix = "UUID"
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
//
// Name(string) -> Lab(enum) -> Browser/OS LAB(choice to branch) -> getBrowserMachineInteractiveInput()/getOSMachineInteractiveInput() -> Realm(string)
func GetMachineInteractiveInput(ctx context.Context, ic UfleetAPI.FleetClient, machine *fleet.Machine) {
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
					input.Desc = NameFormat
					break
				}
				if MachineExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, AlreadyExists)
					break
				}
				machine.Name = value
				input = &Input{
					Key:  "Lab",
					Desc: fmt.Sprintf("%s%s", ChooseLab, createKeyValuePairs(fleet.Lab_name)),
				}
			case "Lab":
				if value == "" || value == "0" {
					machine.Location = &fleet.Location{
						Lab: fleet.Lab(0),
					}
					input = &Input{
						Key:      "Browser/OS LAB",
						Desc:     fmt.Sprintf("%s%s", ChooseLab, BroswerOrOSLab),
						Required: true,
					}
				} else {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil || i < 0 || int(i) >= len(fleet.Lab_name) {
						input = &Input{
							Key:  "Lab",
							Desc: fmt.Sprintf("%s%s%s", WrongInput, ChooseLab, createKeyValuePairs(fleet.Lab_name)),
						}
					} else {
						machine.Location = &fleet.Location{
							Lab: fleet.Lab(int32(i)),
						}
						input = &Input{
							Key: "Realm",
						}
						if getLab(machine.Location.Lab) == Browser {
							// Chorome Browser lab
							getBrowserMachineInteractiveInput(ctx, ic, scanner, machine)
						} else if getLab(machine.Location.Lab) == ACS ||
							getLab(machine.Location.Lab) == ATL {
							// ChromeOS lab
							getOSMachineInteractiveInput(ctx, ic, scanner, machine)
						} else {
							// Unknown or fleet.Lab_LAB_CHROMEOS_SANTIEM
							input = &Input{
								Key:      "Browser/OS LAB",
								Desc:     fmt.Sprintf("%s%s", ChooseLab, BroswerOrOSLab),
								Required: true,
							}
						}
					}
				}
			case "Browser/OS LAB":
				if value == "1" {
					// Chrome Browser lab
					getBrowserMachineInteractiveInput(ctx, ic, scanner, machine)
					input = &Input{
						Key: "Realm",
					}
				} else if value == "2" {
					// Chrome OS lab
					getOSMachineInteractiveInput(ctx, ic, scanner, machine)
					input = &Input{
						Key: "Realm",
					}
				} else {
					input.Desc = fmt.Sprintf("%s%s%s", WrongInput, ChooseLab, BroswerOrOSLab)
				}
			case "Realm":
				machine.Realm = value
				input = nil
			}
			break
		}
	}
}

// getOSMachineInteractiveInput get Chrome OS Machine input in interactive mode
//
// Rack(string) -> Aisle(string) -> Row(string) -> Rack Number(string) -> Shelf(string) -> Position(string)
func getOSMachineInteractiveInput(ctx context.Context, ic UfleetAPI.FleetClient, scanner *bufio.Scanner, machine *fleet.Machine) {
	machine.Device = &fleet.Machine_ChromeosMachine{
		ChromeosMachine: &fleet.ChromeOSMachine{},
	}
	input := &Input{
		Key:      "Rack",
		Required: false,
	}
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
			case "Rack":
				if value != "" && !RackExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
					break
				}
				machine.Location.Rack = value
				input = &Input{
					Key: "Aisle",
				}
			case "Aisle":
				machine.Location.Aisle = value
				input = &Input{
					Key: "Row",
				}
			case "Row":
				machine.Location.Row = value
				input = &Input{
					Key: "Rack Number",
				}
			case "Rack Number":
				machine.Location.RackNumber = value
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
				input = nil
			}
			break
		}
	}
}

// getBrowserMachineInteractiveInput get Browser Machine input in interactive mode
//
// Rack(string, resource) -> DisplayName(string) -> ChromePlatform(string, resource) -> Nic(string, resource) -> KVM(string, resource) -> KVM Port(int) ->
// -> RPM(string, resource) -> RPM Port(int) -> Switch(string, resource) -> Switch Port(int) -> Drac(string, resource) -> DeploymentTicket(string) -> Description(string)
func getBrowserMachineInteractiveInput(ctx context.Context, ic UfleetAPI.FleetClient, scanner *bufio.Scanner, machine *fleet.Machine) {
	machine.Device = &fleet.Machine_ChromeBrowserMachine{
		ChromeBrowserMachine: &fleet.ChromeBrowserMachine{},
	}
	chromePlatforms := getAllChromePlatforms(ctx, ic)
	input := &Input{
		Key:      "Rack",
		Required: false,
	}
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
			case "Rack":
				if value != "" && !RackExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
				} else {
					machine.Location.Rack = value
					input = &Input{
						Key: "DisplayName",
					}
				}
			case "DisplayName":
				machine.GetChromeBrowserMachine().DisplayName = value
				input = &Input{
					Key:  "ChromePlatform",
					Desc: fmt.Sprintf("%s%s", ChooseChromePlatform, createKeyValuePairs(chromePlatforms)),
				}
			case "ChromePlatform":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil || i < 0 || int(i) >= len(chromePlatforms) {
						input.Desc = fmt.Sprintf("%s%s%s", WrongInput, ChooseChromePlatform, createKeyValuePairs(chromePlatforms))
						break
					}
					machine.GetChromeBrowserMachine().ChromePlatform = chromePlatforms[int32(i)]
				}
				input = &Input{
					Key: "Nic",
				}
			case "Nic":
				if value != "" && !NicExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
				} else {
					machine.GetChromeBrowserMachine().Nic = value
					input = &Input{
						Key: "KVM",
					}
				}
			case "KVM":
				if value != "" && !KVMExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
					break
				}
				machine.GetChromeBrowserMachine().KvmInterface = &fleet.KVMInterface{
					Kvm: value,
				}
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
				if value != "" && !RPMExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
					break
				}
				machine.GetChromeBrowserMachine().RpmInterface = &fleet.RPMInterface{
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
					machine.GetChromeBrowserMachine().RpmInterface.Port = int32(i)
				}
				input = &Input{
					Key: "Switch",
				}
			case "Switch":
				if value != "" && !SwitchExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
					break
				}
				machine.GetChromeBrowserMachine().NetworkDeviceInterface = &fleet.SwitchInterface{
					Switch: value,
				}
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
				if value != "" && !DracExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
				} else {
					machine.GetChromeBrowserMachine().Drac = value
					input = &Input{
						Key: "DeploymentTicket",
					}
				}
			case "DeploymentTicket":
				machine.GetChromeBrowserMachine().DeploymentTicket = value
				input = &Input{
					Key: "Description",
				}
			case "Description":
				machine.GetChromeBrowserMachine().Description = value
				input = nil
			}
			break
		}
	}
}

// GetMachinelseInteractiveInput get MachineLSE input in interactive mode
//
// Name(string) -> Broswer/ATL/ACS LAB(choice to branch) -> getBrowserMachinelseInteractiveInput()/getOSMachinelseInteractiveInput() -> Machine(repeated string, resource)
func GetMachinelseInteractiveInput(ctx context.Context, ic UfleetAPI.FleetClient, machinelse *fleet.MachineLSE, update bool) {
	var input *Input
	if update {
		input = &Input{
			Key:      "Name",
			Desc:     NameFormat,
			Required: true,
		}
	} else {
		machinelse.Name = fmt.Sprintf("%s:%s", UUIDPrefix, uuid.New().String())
		input = &Input{
			Key:      "Broswer/ATL/ACS LAB",
			Desc:     fmt.Sprintf("%s%s", ChooseLab, BrowserOrATLOrACSLab),
			Required: true,
		}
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
				exists := MachineLSEExists(ctx, ic, value)
				if update && !exists {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
					break
				}
				if !update && exists {
					input.Desc = fmt.Sprintf("%s%s", value, AlreadyExists)
					break
				}
				machinelse.Name = value
				input = &Input{
					Key:      "Broswer/ATL/ACS LAB",
					Desc:     fmt.Sprintf("%s%s", ChooseLab, BrowserOrATLOrACSLab),
					Required: true,
				}
			case "Broswer/ATL/ACS LAB":
				input = &Input{
					Key:      "Machine (y/n)",
					Desc:     fmt.Sprintf("%sMachine?", OptionToEnter),
					Required: true,
				}
				if value == "1" {
					// Browser lab
					machinelse.Lse = &fleet.MachineLSE_ChromeBrowserMachineLse{
						ChromeBrowserMachineLse: &fleet.ChromeBrowserMachineLSE{},
					}
					getBrowserMachinelseInteractiveInput(ctx, ic, scanner, machinelse)
				} else if value == "2" || value == "3" {
					// ChromeOS lab
					machinelse.Lse = &fleet.MachineLSE_ChromeosMachineLse{
						ChromeosMachineLse: &fleet.ChromeOSMachineLSE{},
					}
					if value == "2" {
						// ATL lab
						getOSMachinelseInteractiveInput(ctx, ic, scanner, machinelse, false)
					} else {
						// ACS lab
						getOSMachinelseInteractiveInput(ctx, ic, scanner, machinelse, true)
					}
				} else {
					input = &Input{
						Key:      "Broswer/ATL/ACS LAB",
						Desc:     fmt.Sprintf("%s%s%s", WrongInput, ChooseLab, BrowserOrATLOrACSLab),
						Required: true,
					}
				}
			// repeated Machines
			case "Machine (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					if machinelse.GetMachines() == nil {
						machinelse.Machines = make([]string, 0, 0)
					}
					input = &Input{
						Key: "Machine",
					}
				} else if value == "n" {
					input = nil
				} else {
					input = &Input{
						Key:      "Machine (y/n)",
						Desc:     fmt.Sprintf("%s%sMachine?", WrongInput, OptionToEnter),
						Required: true,
					}
				}
			case "Machine":
				if value != "" && !MachineExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
					break
				}
				machinelse.Machines = append(machinelse.GetMachines(), value)
				input = &Input{
					Key:      "Machine (y/n)",
					Desc:     fmt.Sprintf("%sMachine?", OptionToEnterMore),
					Required: true,
				}
			}
			break
		}
	}
}

// getOSMachinelseInteractiveInput get ChormeOS MachineLSE input in interactive mode
//
// Hostname(string) -> MachineLSEPrototype(string, resource) -> DUT or Server(choice to branch) -> getOSDevicelseInteractiveInput()/getOSServerlseInteractiveInput()
func getOSMachinelseInteractiveInput(ctx context.Context, ic UfleetAPI.FleetClient, scanner *bufio.Scanner, machinelse *fleet.MachineLSE, acs bool) {
	input := &Input{
		Key:      "Hostname",
		Required: true,
	}
	machineLSEPrototypes := getAllMachineLSEPrototypes(ctx, ic)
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
			case "Hostname":
				machinelse.Hostname = value
				input = &Input{
					Key:  "MachineLSEPrototype",
					Desc: fmt.Sprintf("%s%s", ChooseMachineLSEPrototype, createKeyValuePairs(machineLSEPrototypes)),
				}
			case "MachineLSEPrototype":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil || i < 0 || int(i) >= len(machineLSEPrototypes) {
						input.Desc = fmt.Sprintf("%s%s%s", WrongInput, ChooseMachineLSEPrototype, createKeyValuePairs(machineLSEPrototypes))
						break
					}
					machinelse.MachineLsePrototype = machineLSEPrototypes[int32(i)]
				}
				input = &Input{
					Key:      "DUT or Server",
					Desc:     fmt.Sprintf("%s%s", ChooseOption, DutOrServer),
					Required: true,
				}
			// ChromeOSMachineLSE
			case "DUT or Server":
				input = nil
				if value == "1" {
					// ChromeOSDeviceLse
					machinelse.GetChromeosMachineLse().ChromeosLse = &fleet.ChromeOSMachineLSE_Dut{
						Dut: &fleet.ChromeOSDeviceLSE{},
					}
					getOSDevicelseInteractiveInput(ctx, ic, scanner, machinelse, acs)
				} else if value == "2" {
					// ChromeOSServerLse
					machinelse.GetChromeosMachineLse().ChromeosLse = &fleet.ChromeOSMachineLSE_Server{
						Server: &fleet.ChromeOSServerLSE{},
					}
					getOSServerlseInteractiveInput(ctx, ic, scanner, machinelse)
				} else {
					input = &Input{
						Key:      "DUT or Server",
						Desc:     fmt.Sprintf("%s%s%s", WrongInput, ChooseOption, DutOrServer),
						Required: true,
					}
				}
			}
			break
		}
	}
}

// getOSDevicelseInteractiveInput get ChromeOSDeviceLSE input in interactive mode
//
// RPM(string, resource) -> RPM Port(int) -> Switch(string, resource) -> Switch Port(int) -> DUT Hostname(string) ->
// -> Servo Hostname(string) -> Servo Port(int) -> Servo Serial(string) -> Servo Type(string) -> Pools(repeated string) -> getACSLabConfig()
func getOSDevicelseInteractiveInput(ctx context.Context, ic UfleetAPI.FleetClient, scanner *bufio.Scanner, machinelse *fleet.MachineLSE, acs bool) {
	input := &Input{
		Key: "RPM",
	}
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
			// ChromeOSDeviceLSE
			// RPMInterface
			case "RPM":
				if value != "" && !RPMExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
					break
				}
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
				if value != "" && !SwitchExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().NetworkDeviceInterface = &fleet.SwitchInterface{
					Switch: value,
				}
				if value != "" {
					input = &Input{
						Key: "Switch Port",
					}
				} else {
					input = &Input{
						Key: "DUT Hostname",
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
					Key: "DUT Hostname",
				}
			// DeviceUnderTest Dut Config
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
					if acs {
						getACSLabConfig(scanner, machinelse)
					}
					input = nil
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
			}
			break
		}
	}
}

// getACSLabConfig get ACSLab Config input in interactive mode
//
// Chameleon Peripherals(repeated enum) -> Audio Board(bool) -> Cameras(repeated enum) -> Audio Box(bool) -> Atrus(bool) -> Wificell(bool) ->
// -> AntennaConnection(enum) -> Router(enum) -> Touch Mimo(bool) -> Carrier(string) -> Camerabox(bool) -> Chaos(bool) -> Cable(repeated enum) -> Camerabox Info(enum)
func getACSLabConfig(scanner *bufio.Scanner, machinelse *fleet.MachineLSE) {
	machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().Chameleon = &chromeos.Chameleon{}
	input := &Input{
		Key:      "Chameleon Peripherals (y/n)",
		Desc:     fmt.Sprintf("%sChameleon Peripheral?", OptionToEnter),
		Required: true,
	}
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
				if err != nil || i < 0 || int(i) >= len(chromeos.ChameleonType_name) {
					input = &Input{
						Key:      "Chameleon Peripheral",
						Desc:     fmt.Sprintf("%s%s%s", WrongInput, ChooseChameleonType, createKeyValuePairs(chromeos.ChameleonType_name)),
						Required: true,
					}
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().ChameleonPeripherals =
					append(machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetChameleon().GetChameleonPeripherals(), chromeos.ChameleonType(int32(i)))
				input = &Input{
					Key:      "Chameleon Peripherals (y/n)",
					Desc:     fmt.Sprintf("%sChameleon Peripheral?", OptionToEnterMore),
					Required: true,
				}
			// bool Audio Board
			case "Audio Board (y/n)":
				input = &Input{
					Key:      "Cameras (y/n)",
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
			case "Cameras (y/n)":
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
						Key:      "Cameras (y/n)",
						Desc:     fmt.Sprintf("%s%sCamera?", WrongInput, OptionToEnter),
						Required: true,
					}
				}
			case "Camera":
				i, err := strconv.ParseInt(value, 10, 32)
				if err != nil || i < 0 || int(i) >= len(chromeos.CameraType_name) {
					input = &Input{
						Key:      "Camera",
						Desc:     fmt.Sprintf("%s%s%s", WrongInput, ChooseCameraType, createKeyValuePairs(chromeos.CameraType_name)),
						Required: true,
					}
					break
				}
				camera := &chromeos.Camera{
					CameraType: chromeos.CameraType(int32(i)),
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().ConnectedCamera =
					append(machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetConnectedCamera(), camera)
				input = &Input{
					Key:      "Cameras (y/n)",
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
				if err != nil || i < 0 || int(i) >= len(chromeos.Wifi_AntennaConnection_name) {
					input = &Input{
						Key:  "AntennaConnection",
						Desc: fmt.Sprintf("%s%s%s", WrongInput, ChooseAntennaConnection, createKeyValuePairs(chromeos.Wifi_AntennaConnection_name)),
					}
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetWifi().AntennaConn = chromeos.Wifi_AntennaConnection(int32(i))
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
				if err != nil || i < 0 || int(i) >= len(chromeos.Wifi_Router_name) {
					input = &Input{
						Key:  "Router",
						Desc: fmt.Sprintf("%s%s%s", WrongInput, ChooseRouter, createKeyValuePairs(chromeos.Wifi_Router_name)),
					}
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().GetWifi().Router = chromeos.Wifi_Router(int32(i))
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
				if err != nil || i < 0 || int(i) >= len(chromeos.CableType_name) {
					input = &Input{
						Key:      "Cable",
						Desc:     fmt.Sprintf("%s%s%s", WrongInput, ChooseCableType, createKeyValuePairs(chromeos.CableType_name)),
						Required: true,
					}
					break
				}
				cable := &chromeos.Cable{
					Type: chromeos.CableType(int32(i)),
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
				if err != nil || i < 0 || int(i) >= len(chromeos.Camerabox_Facing_name) {
					input = &Input{
						Key:  "Camerabox Info",
						Desc: fmt.Sprintf("%s%s%s", WrongInput, ChooseCameraboxFacing, createKeyValuePairs(chromeos.Camerabox_Facing_name)),
					}
					break
				}
				machinelse.GetChromeosMachineLse().GetDut().GetConfig().GetPeripherals().CameraboxInfo = &chromeos.Camerabox{
					Facing: chromeos.Camerabox_Facing(int32(i)),
				}
				input = nil
			}
			break
		}
	}
}

// getOSServerlseInteractiveInput get ChromeOSDeviceLSE input in interactive mode
//
// Vlan(string, resource) ->
func getOSServerlseInteractiveInput(ctx context.Context, ic UfleetAPI.FleetClient, scanner *bufio.Scanner, machinelse *fleet.MachineLSE) {
	input := &Input{
		Key: "Vlan",
	}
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
			// ChromeOSServerLSE
			// Vlan
			case "Vlan":
				if value != "" && !VlanExists(ctx, ic, value) {
					input.Desc = fmt.Sprintf("%s%s", value, DoesNotExist)
					break
				}
				machinelse.GetChromeosMachineLse().GetServer().SupportedRestrictedVlan = value
				input = nil
			}
			break
		}
	}
}

// getBrowserMachinelseInteractiveInput get Browser MachineLSE input in interactive mode
//
// Hostname(string) -> MachineLSEPrototype(string, resource) -> VMs(repeated) -> VM Name(string) -> VM OS Version(string) ->
// VM OS Description(string) -> VM Mac Address(string) -> VM Hostname(string)
func getBrowserMachinelseInteractiveInput(ctx context.Context, ic UfleetAPI.FleetClient, scanner *bufio.Scanner, machinelse *fleet.MachineLSE) {
	input := &Input{
		Key:      "Hostname",
		Required: true,
	}
	machineLSEPrototypes := getAllMachineLSEPrototypes(ctx, ic)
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
			case "Hostname":
				machinelse.Hostname = value
				input = &Input{
					Key:  "MachineLSEPrototype",
					Desc: fmt.Sprintf("%s%s", ChooseMachineLSEPrototype, createKeyValuePairs(machineLSEPrototypes)),
				}
			case "MachineLSEPrototype":
				if value != "" {
					i, err := strconv.ParseInt(value, 10, 32)
					if err != nil || i < 0 || int(i) >= len(machineLSEPrototypes) {
						input.Desc = fmt.Sprintf("%s%s%s", WrongInput, ChooseMachineLSEPrototype, createKeyValuePairs(machineLSEPrototypes))
						break
					}
					machinelse.MachineLsePrototype = machineLSEPrototypes[int32(i)]
				}
				input = &Input{
					Key:      "VMs (y/n)",
					Desc:     fmt.Sprintf("%sVM?", OptionToEnter),
					Required: true,
				}
			// ChromeBrowserMachineLSE
			// repeated VMs
			case "VMs (y/n)":
				value = strings.ToLower(value)
				if value == "y" {
					if machinelse.GetChromeBrowserMachineLse().GetVms() == nil {
						machinelse.GetChromeBrowserMachineLse().Vms = make([]*fleet.VM, 0, 0)
					}
					input = &Input{
						Key: "VM Name",
					}
				} else if value == "n" {
					input = nil
				} else {
					input = &Input{
						Key:      "VMs (y/n)",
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
					Key:      "VMs (y/n)",
					Desc:     fmt.Sprintf("%sVM?", OptionToEnterMore),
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
		s = fmt.Sprintf("%s%d = \"%s\"\n", s, k, m[k])
	}
	return s
}

func getLab(lab fleet.Lab) string {
	switch lab {
	case fleet.Lab_LAB_CHROME_ATLANTA,
		fleet.Lab_LAB_DATACENTER_ATL97,
		fleet.Lab_LAB_DATACENTER_IAD97,
		fleet.Lab_LAB_DATACENTER_MTV96,
		fleet.Lab_LAB_DATACENTER_MTV97,
		fleet.Lab_LAB_DATACENTER_FUCHSIA:
		return Browser
	case fleet.Lab_LAB_CHROMEOS_DESTINY,
		fleet.Lab_LAB_CHROMEOS_PROMETHEUS,
		fleet.Lab_LAB_CHROMEOS_ATLANTIS:
		return ATL
	case fleet.Lab_LAB_CHROMEOS_LINDAVISTA:
		return ACS
	default:
		return Unknown
	}
}

// getAllChromePlatforms gets all ChromePlatforms in the system
func getAllChromePlatforms(ctx context.Context, ic UfleetAPI.FleetClient) map[int32]string {
	m := make(map[int32]string)
	var pageToken string
	var index int32
	for {
		req := &UfleetAPI.ListChromePlatformsRequest{
			PageSize:  int32(maxPageSize),
			PageToken: pageToken,
		}
		res, err := ic.ListChromePlatforms(ctx, req)
		if err != nil {
			return m
		}
		for _, cp := range res.GetChromePlatforms() {
			m[index] = UfleetUtil.RemovePrefix(cp.GetName())
			index++
		}
		pageToken = res.GetNextPageToken()
		if pageToken == "" {
			break
		}
	}
	return m
}

// getAllMachineLSEPrototypes gets all MachineLSEPrototypes in the system
func getAllMachineLSEPrototypes(ctx context.Context, ic UfleetAPI.FleetClient) map[int32]string {
	m := make(map[int32]string)
	var pageToken string
	var index int32
	for {
		req := &UfleetAPI.ListMachineLSEPrototypesRequest{
			PageSize:  int32(maxPageSize),
			PageToken: pageToken,
		}
		res, err := ic.ListMachineLSEPrototypes(ctx, req)
		if err != nil {
			return m
		}
		for _, cp := range res.GetMachineLSEPrototypes() {
			m[index] = UfleetUtil.RemovePrefix(cp.GetName())
			index++
		}
		pageToken = res.GetNextPageToken()
		if pageToken == "" {
			break
		}
	}
	return m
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
