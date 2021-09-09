package cros

import (
	"strings"
)

// DUTPowerInfo holds info about battery and ac power.
type DUTPowerInfo struct {
	RawOutput string
	PowerInfo map[string]map[string]string
}

// NewDUTPowerInfo initialize a new DUTPowerInfo sturct.
func NewDUTPowerInfo(rawOutput string) *DUTPowerInfo {
	return &DUTPowerInfo{
		RawOutput: rawOutput,
		PowerInfo: getPowerSupplyInfoInMap(rawOutput),
	}
}

// PowerByAC checks whether the DUT is powered by AC.
func (p *DUTPowerInfo) PowerByAC() bool {
	return p.PowerInfo["Line Power"]["online"] == "yes"
}

// PowerByBattery checks whether the DUT is powered by battery.
func (p *DUTPowerInfo) PowerByBattery() bool {
	_, ok := p.PowerInfo["Battery"]
	return ok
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
