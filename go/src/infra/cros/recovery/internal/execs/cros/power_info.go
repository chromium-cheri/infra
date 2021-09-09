package cros

import (
	"context"
	"strconv"
	"strings"

	"infra/cros/recovery/internal/execs"
)

// DUTPowerInfo holds info about battery and ac power.
type DUTPowerInfo struct {
	// Output of power_supply_info:
	//     Device: Line Power
	//       online:                  no
	//       type:                    Mains
	//       voltage (V):             0
	//       current (A):             0
	//     Device: Battery
	//       state:                   Discharging
	//       percentage:              95.9276
	//       technology:              Li-ion

	//     Above output shows two devices, Line Power and Battery, with details of
	//     each device listed. This function parses the output into a dictionary,
	//     with key being the device name, and value being a dictionary of details
	//     of the device info.
	RawOutput string
	// The map of power_supply_info, e.g.,
	// {
	// 'Line Power': {
	// 	'online': 'yes',
	// 	'type': 'main'},
	// 'Battery': {
	//  'vendor': 'xyz',
	//	'percentage': '100'}
	// }
	PowerInfo map[string]map[string]string
}

// NewDUTPowerInfo initialize a new DUTPowerInfo sturct.
func ReadPowerInfo(ctx context.Context, args *execs.RunArgs) *DUTPowerInfo {
	r := args.Access.Run(ctx, args.ResourceName, "power_supply_info")
	p := getPowerSupplyInfoInMap(strings.TrimSpace(r.Stdout))
	return &DUTPowerInfo{
		RawOutput: r.Stdout,
		PowerInfo: p,
	}
}

// PowerByAC confirms the DUT is powered by AC.
func (p *DUTPowerInfo) PowerByAC() bool {
	if _, ok := p.PowerInfo["Line Power"]; ok {
		if _, ok := p.PowerInfo["Line Power"]["online"]; ok {
			return p.PowerInfo["Line Power"]["online"] == "yes"
		}
	}
	return false
}

// PowerByBattery confirms the DUT is powered by battery.
func (p *DUTPowerInfo) PowerByBattery() bool {
	_, ok := p.PowerInfo["Battery"]
	return ok
}

// isBatteryDischarging confirms the DUT's battery is discharging.
func (p *DUTPowerInfo) isBatteryDischarging() bool {
	if _, ok := p.PowerInfo["Battery"]; ok {
		if _, ok := p.PowerInfo["Battery"]["state"]; ok {
			charging_state := p.PowerInfo["Battery"]["state"]
			return charging_state == "Discharging"
		}
	}
	return false
}

// isBatteryLevelNotEnough confirms the DUT's battery has not enough charge.
func (p *DUTPowerInfo) isBatteryLevelNotEnough() bool {
	if _, ok := p.PowerInfo["Battery"]; ok {
		if _, ok := p.PowerInfo["Battery"]["percentage"]; ok {
			battery_level, _ := strconv.ParseFloat(p.PowerInfo["Battery"]["percentage"], 64)
			return battery_level < 90
		}
	}
	return false
}

// getPowerSupplyInfoInMap is a helper function to get power supply information for isPowerBatteryPlugged and isPowerACPlugged.
func getPowerSupplyInfoInMap(rawOutput string) map[string]map[string]string {
	info := map[string]map[string]string{}
	device_name := ""
	device_info := map[string]string{}
	temp_result := strings.Split(rawOutput, "\n")
	for _, eachLine := range temp_result {
		pair := []string{}
		for _, value := range strings.Split(eachLine, ":") {
			pair = append(pair, strings.TrimSpace(value))
		}
		if len(pair) != 2 {
			continue
		}
		if pair[0] == "Device" {
			if device_name != "" {
				info[device_name] = device_info
			}
			device_name = pair[1]
			device_info = map[string]string{}
		} else {
			device_info[pair[0]] = pair[1]
		}
	}
	if _, ok := info[device_name]; !ok && device_name != "" {
		info[device_name] = device_info
	}
	return info
}
