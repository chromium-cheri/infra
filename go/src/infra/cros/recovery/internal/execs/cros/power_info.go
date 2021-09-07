package cros

import (
	"strings"
)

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
