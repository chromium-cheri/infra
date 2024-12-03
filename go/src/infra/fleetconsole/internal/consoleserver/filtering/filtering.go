// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package filtering

import (
	"fmt"

	"go.chromium.org/luci/common/data/aip160"

	"infra/fleetconsole/api/fleetconsolerpc"
	"infra/fleetconsole/internal/consoleserver/dimensions"
)

func FilterDevices(devices []*fleetconsolerpc.Device, filter string) ([]*fleetconsolerpc.Device, error) {
	ast, err := aip160.ParseFilter(filter)
	if err != nil {
		return nil, err
	}

	if ast == nil {
		return devices, nil
	}

	filteredDevices := []*fleetconsolerpc.Device{}
	for _, device := range devices {
		satisfies, err := deviceSatisfiesFilters(ast, device)
		if err != nil {
			return nil, err
		}

		if satisfies {
			filteredDevices = append(filteredDevices, device)
		}
	}
	return filteredDevices, nil
}

func getDeviceProperty(path string, device *fleetconsolerpc.Device) (bool, string) {
	dimensionDescriptor, ok := dimensions.GetDimensionDescriptorsMap()[path]

	if !ok {
		return false, ""
	}

	return true, dimensionDescriptor.StringValueGetter(device)
}

func deviceSatisfiesFilters(filter *aip160.Filter, device *fleetconsolerpc.Device) (bool, error) {
	propertyGetter := func(s string) (bool, string) {
		return getDeviceProperty(s, device)
	}

	deviceSatisfiesGlobalProperty := func(s string) (bool, error) {
		return false, fmt.Errorf("global properties are not supported. Got: %s", s)
	}

	return SatisfiesFilters(filter, propertyGetter, deviceSatisfiesGlobalProperty)
}
