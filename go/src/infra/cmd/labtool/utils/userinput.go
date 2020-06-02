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
)

// Interactive mode messages for user input
const (
	NameFormat        string = "Name must contain only 4-63 characters, ASCII letters, numbers and special characters -._:"
	InputDetails      string = "Please enter the details: "
	RequiredField     string = "is a required field. It cannot be blank/empty."
	WrongInput        string = "\n  WRONG INPUT!!\n"
	ChooseOption      string = "\n Choose an option\n"
	OptionToEnter     string = "\nDo you want to enter a "
	OptionToEnterMore string = "\nDo you want to enter one more "
	ChooseLab         string = "\n Choose a Lab\n"
	BroswerOrOSLab    string = "1=\"Browser Lab\"\n2=\"OS Lab\"\n"
	DutOrServer       string = "1=\"DUT\"\n2=\"Server\"\n"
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
	var osLab bool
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
				input = &Input{
					Key: "Rack",
				}
				if machine.Location.Lab == fleet.Lab_LAB_UNSPECIFIED {
					input = &Input{
						Key:      "Browser/OS LAB",
						Desc:     fmt.Sprintf("%s%s", ChooseLab, BroswerOrOSLab),
						Required: true,
					}
				} else if i >= 7 && i <= 11 {
					// Chorome Browser lab
					machine.Device = &fleet.Machine_ChromeBrowserMachine{
						ChromeBrowserMachine: &fleet.ChromeBrowserMachine{},
					}
				} else {
					// ChromeOS lab
					osLab = true
					machine.Device = &fleet.Machine_ChromeosMachine{
						ChromeosMachine: &fleet.ChromeOSMachine{},
					}
				}
			case "Browser/OS LAB":
				input = &Input{
					Key: "Rack",
				}
				if value == "1" {
					// Chrome Browser lab
					machine.Device = &fleet.Machine_ChromeBrowserMachine{
						ChromeBrowserMachine: &fleet.ChromeBrowserMachine{},
					}
				} else if value == "2" {
					// Chrome OS lab
					osLab = true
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
			case "Rack":
				machine.Location.Rack = value
				if osLab {
					input = &Input{
						Key: "Aisle",
					}
				} else {
					input = &Input{
						Key: "DisplayName",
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
				input = &Input{
					Key: "Realm",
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
