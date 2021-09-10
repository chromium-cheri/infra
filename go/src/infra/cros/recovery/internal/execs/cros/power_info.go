package cros

import (
	"context"
	"strconv"
	"strings"

	"go.chromium.org/luci/common/errors"
	"infra/cros/recovery/internal/execs"
)

// dutPowerInfo holds info about battery and ac power.
type dutPowerInfo struct {
	// The map of power_supply_info, e.g.,
	// {
	// 'Line Power': {
	// 	'online': 'yes',
	// 	'type': 'main'},
	// 'Battery': {
	//  'vendor': 'xyz',
	//	'percentage': '100'}
	// }
	powerInfo map[string]map[string]string
}

// NewDUTPowerInfo initialize a new DUTPowerInfo sturct.
// Output from the "power_supply_info" looks like this:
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
func ReadPowerInfo(ctx context.Context, args *execs.RunArgs) (*dutPowerInfo, error) {
	r := args.Access.Run(ctx, args.ResourceName, "power_supply_info")
	if r.ExitCode != 0 {
		return nil, errors.Reason("read power information: failed with code %d and %q", r.ExitCode, r.Stderr).Err()
	}
	p := getPowerSupplyInfoInMap(strings.TrimSpace(r.Stdout))
	return &dutPowerInfo{
		powerInfo: p,
	}, nil
}

// PowerByAC confirms the DUT is powered by AC.
func (p *dutPowerInfo) PowerByAC() (bool, error) {
	if _, ok := p.powerInfo["Line Power"]; ok {
		if _, ok := p.powerInfo["Line Power"]["online"]; ok {
			return strings.ToLower(p.powerInfo["Line Power"]["online"]) == "yes", nil
		} else {
			return false, errors.Reason("No online info found in the Line Power inforamtion.").Err()
		}
	} else {
		return false, errors.Reason("No Line Power inforamtion found in the command line output.").Err()
	}
}

// HasBattery confirms the DUT is powered by battery.
func (p *dutPowerInfo) HasBattery() (bool, error) {
	if _, ok := p.powerInfo["Battery"]; ok {
		return ok, nil
	} else {
		return false, errors.Reason("No Battery inforamtion found in the command line output.").Err()
	}
}

// IsBatteryDischarging confirms the DUT's battery is discharging.
func (p *dutPowerInfo) IsBatteryDischarging() (bool, error) {
	if _, ok := p.powerInfo["Battery"]; ok {
		if _, ok := p.powerInfo["Battery"]["state"]; ok {
			charging_state := p.powerInfo["Battery"]["state"]
			return charging_state == "Discharging", nil
		} else {
			return false, errors.Reason("No charging state information found in the Battery information").Err()
		}
	} else {
		return false, errors.Reason("No Battery inforamtion found in the command line output.").Err()
	}
}

// BatteryLevel returns the DUT's battery battery level.
func (p *dutPowerInfo) BatteryLevel() (float64, error) {
	if _, ok := p.powerInfo["Battery"]; ok {
		if _, ok := p.powerInfo["Battery"]["percentage"]; ok {
			if battery_level, err := strconv.ParseFloat(p.powerInfo["Battery"]["percentage"], 64); err != nil {
				return -1, errors.Annotate(err, "error converting battery percentage to float").Err()
			} else {
				return battery_level, nil
			}
		}
	}
	return -1, errors.Reason("error reading DUT's current battery level").Err()
}

// getPowerSupplyInfoInMap is a helper function to get power supply information for isPowerBatteryPlugged and isPowerACPlugged.
func getPowerSupplyInfoInMap(rawOutput string) map[string]map[string]string {
	info := map[string]map[string]string{}
	device_name := ""
	device_info := map[string]string{}
	temp_result := strings.Split(rawOutput, "\n")
	for _, eachLine := range temp_result {
		pairs := strings.Split(eachLine, ":")
		if len(pairs) != 2 {
			continue
		}
		key := strings.TrimSpace(pairs[0])
		val := strings.TrimSpace(pairs[1])
		if key == "Device" {
			if device_name != "" {
				info[device_name] = device_info
			}
			device_name = val
			device_info = map[string]string{}
		} else {
			device_info[key] = val
		}
	}
	if _, ok := info[device_name]; !ok && device_name != "" {
		info[device_name] = device_info
	}
	return info
}
