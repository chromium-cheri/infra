// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"

	"infra/fleetconsole/internal/database/devicesdb"
	"infra/fleetconsole/internal/devicemanagerclient"
	"infra/fleetconsole/internal/site"
	"infra/fleetconsole/internal/ufsclient"
	"infra/unifiedfleet/api/ufsclients"
)

// CompareDevicesCommand gets all devices from ufs and device manager and compares them
var CompareDevicesCommand *subcommands.Command = &subcommands.Command{
	UsageLine: "compare-devices [options...]",
	ShortDesc: "Compares ufs and device manager devices",
	LongDesc:  "Gets all devices from ufs and device manager and compares them highlighting any differences",
	CommandRun: func() subcommands.CommandRun {
		c := &compareDevicesCommand{}
		c.Flags.BoolVar(&c.prod, "prod", false, `if set calls ufs and dm prod instead of dev`)
		c.Init()
		return c
	},
}

type compareDevicesCommand struct {
	site.Subcommand
	prod bool
}

func (c *compareDevicesCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.innerRun(ctx, a, args, env)
	return c.Done(ctx, err)
}

func (c *compareDevicesCommand) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	dmURL := devicemanagerclient.DMDevURL
	ufsURL := ufsclient.UfsDevURL
	if c.prod {
		dmURL = devicemanagerclient.DMProdURL
		ufsURL = ufsclient.UfsProdURL
	}

	// deviceManagerClient, err := serverlib.GetDeviceManagerClient(ctx, cloudProject)
	deviceManagerClient, err := dmClient(ctx, dmURL, c.AuthFlags)

	if err != nil {
		return err
	}
	dmDevices, err := devicemanagerclient.GetAllDmDevices(
		ctx,
		&devicemanagerclient.Client{Leaser: deviceManagerClient},
	)
	if err != nil {
		return err
	}

	dmDevicesMap := make(map[string]*devicesdb.DeviceDAO)
	for _, d := range dmDevices {
		dbDevice := devicesdb.FromDeviceManagerDevice(d)
		dmDevicesMap[dbDevice.Id] = dbDevice
	}

	ufsClient, err := ufsclients.NewUFSClientFromCLI(ctx, ufsURL, &c.AuthFlags, nil)
	if err != nil {
		return err
	}
	ufsDevices, err := ufsclient.GetAllUfsDevices(ctx, ufsClient)
	if err != nil {
		return err
	}

	ufsDevicesMap := make(map[string]*devicesdb.DeviceDAO)
	for _, d := range ufsDevices {
		dbDevice := devicesdb.FromUfsDevice(d)
		if dbDevice == nil {
			fmt.Printf("WHAT IS GOING ONd: %v\n", d)
			panic(0)
		}
		ufsDevicesMap[dbDevice.Id] = dbDevice
	}

	fmt.Printf("DM_count=%d, UFS_count=%d\n", len(dmDevices), len(ufsDevices))

	var allDiffs []string
	for id, ufsDevice := range ufsDevicesMap {
		dmDevice := dmDevicesMap[id]
		if dmDevice == nil {
			allDiffs = append(allDiffs, "Missing from DM "+id)
			continue
		}

		allDiffs = append(allDiffs, compareDevice(dmDevice, ufsDevice))
	}

	for id := range dmDevicesMap {
		ufsDevice := ufsDevicesMap[id]
		if ufsDevice == nil {
			allDiffs = append(allDiffs, "Missing from UFS "+id)
		}
	}
	slices.Sort(allDiffs)

	diffCount := 0
	missingCount := 0
	extraCount := 0
	correctCount := 0
	for _, diff := range allDiffs {
		if strings.HasPrefix(diff, "Missing from UFS") {
			missingCount += 1
			continue
		}
		if strings.HasPrefix(diff, "Missing from DM") {
			extraCount += 1
			continue
		}
		if diff != "" {
			diffCount += 1
			continue
		}

		correctCount += 1
	}
	fmt.Printf("Found %d differences\n", diffCount)
	fmt.Printf("Found %d missing\n", missingCount)
	fmt.Printf("Found %d extra\n", extraCount)
	fmt.Printf("Found %d correct\n", correctCount)

	fmt.Println()
	fmt.Println()
	prettyMap, _ := json.MarshalIndent(allWrongLabelCount, "", "\t")
	fmt.Printf("all wrong labels: %v", string(prettyMap))
	fmt.Println()
	fmt.Println()

	for _, diff := range allDiffs {
		if diff == "" {
			continue
		}
		fmt.Println("-------------------------------------")
		fmt.Println(diff)
	}

	return nil
}

var knownWrong = []string{
	"Type",
	//labels
	// "version_info_os_type",
	// "version_info_os",
	// "label-servo_state",
	// "label-servo",
}

func compareDevice(dmDevice, ufsDevice *devicesdb.DeviceDAO) string {
	diffs := ""

	diffs += diffString("DutId", dmDevice.DutId, ufsDevice.DutId)
	// diffs += diffString("Type", dmDevice.Type, ufsDevice.Type)
	// diffs += addDiff("State", dmDevice.State, ufsDevice.State)

	if dmDevice.Address != nil && ufsDevice.Address != nil {
		diffs += diffString("Port", dmDevice.Address.Port, ufsDevice.Address.Port)
		diffs += diffString("Host", dmDevice.Address.Host, ufsDevice.Address.Host)
	} else {
		if dmDevice.Address == nil && ufsDevice.Address != nil {
			if ufsDevice.Address.Port != 0 && ufsDevice.Address.Host != "" {
				diffs += diffString("Address", dmDevice.Address, ufsDevice.Address)
			}
		}
		if dmDevice.Address != nil && ufsDevice.Address == nil {
			if dmDevice.Address.Port != 0 && dmDevice.Address.Host != "" {
				diffs += diffString("Address", dmDevice.Address, ufsDevice.Address)
			}
		}

	}

	for label := range dmDevice.DeviceSpec.Labels {
		if slices.Contains(knownWrong, label) {
			continue
		}

		dmValue := "UNDEFINED"
		if dmDevice.DeviceSpec.Labels[label] != nil {
			dmValue = strings.Join(dmDevice.DeviceSpec.Labels[label].Values, ", ")
		}

		ufsValue := "UNDEFINED"
		if ufsDevice.DeviceSpec.Labels[label] != nil {
			ufsValue = strings.Join(ufsDevice.DeviceSpec.Labels[label].Values, ", ")
		}

		diffs += diffString("label."+label, dmValue, ufsValue)
	}

	if diffs != "" {
		diffs = diffString("legend", "DM", "UFS") + diffs
		diffs = "DIFF - " + dmDevice.Id + " -\n" + diffs
	}
	return diffs
}

var allWrongLabelCount = make(map[string]int)

func diffString(label string, s1, s2 any) string {
	if s1 == s2 {
		return ""
	}
	allWrongLabelCount[label] += 1

	return fmt.Sprintf("%s: %v\t | \t %v\n", label, s1, s2)
}
