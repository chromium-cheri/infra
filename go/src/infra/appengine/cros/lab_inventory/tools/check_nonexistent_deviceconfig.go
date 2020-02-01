// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"fmt"
	dev_proto "go.chromium.org/chromiumos/infra/proto/go/device"
	"infra/libs/skylab/inventory"
	"sort"
	"strings"
)

type dcToAdd struct {
	configIDStr   string
	deviceConfigs []*dev_proto.Config
	correctDC     *dev_proto.Config
	hostnames     []string
}

func checkMissingDC(duts []*inventory.DeviceUnderTest, dcMap map[string]*dev_proto.Config) {
	m := make(map[string][]*dev_proto.Config)
	mh := make(map[string][]string)
	for _, olddut := range duts {
		specs := olddut.GetCommon()
		if specs.GetLabels().GetOsType() != inventory.SchedulableLabels_OS_TYPE_CROS {
			continue
		}
		newDeviceConfig := getDC(specs)
		idStr := getIDForDeviceConfig(newDeviceConfig)
		m[idStr] = append(m[idStr], newDeviceConfig)
		mh[idStr] = append(mh[idStr], specs.GetHostname())
	}

	hostToRDMap := make(map[string]string, 0)
	for _, d := range duts {
		hostToRDMap[d.GetCommon().GetHostname()] = d.GetCommon().GetLabels().GetReferenceDesign()
	}

	dcToAdds := make([]dcToAdd, 0)
	for k, v := range m {
		dc, ok := dcMap[k]
		if !ok {
			dcToAdds = append(dcToAdds, dcToAdd{
				configIDStr:   k,
				deviceConfigs: v,
				hostnames:     mh[k],
			})
		} else {
			rightDC := getMajorityDC(v, hostToRDMap)
			f1 := getSortedHF(dc.HardwareFeatures)
			f2 := getSortedHF(rightDC.HardwareFeatures)
			if f1 != f2 {
				fmt.Println(v[0].GetId())
				fmt.Println(f1)
				fmt.Println(f2)
				fmt.Println("")
			}
		}
	}

	sort.SliceStable(dcToAdds, func(i, j int) bool {
		return dcToAdds[i].configIDStr < dcToAdds[j].configIDStr
	})
	parse(hostToRDMap, dcToAdds, mh)
}

func getSortedHF(hfs []dev_proto.Config_HardwareFeature) string {
	sort.SliceStable(hfs, func(i, j int) bool {
		return hfs[i] < hfs[j]
	})
	var s []string
	for _, h := range hfs {
		s = append(s, h.String())
	}
	return strings.Join(s, ",")
}

func parse(hostToRDMap map[string]string, dcToAdds []dcToAdd, mh map[string][]string) {
	for _, dc := range dcToAdds {
		referenceDesign := ""
		for _, h := range dc.hostnames {
			r, ok := hostToRDMap[h]
			if ok && r != "" {
				referenceDesign = r
			}
		}

		rightDC := getMajorityDC(dc.deviceConfigs, hostToRDMap)
		fmt.Println(referenceDesign)
		fmt.Println(rightDC)
		fmt.Println(dc.correctDC)
		fmt.Printf("non existing dc: %s, %#v\n\n", dc.configIDStr, mh[dc.configIDStr])
	}
}

func getMajorityDC(dcs []*dev_proto.Config, m map[string]string) *dev_proto.Config {
	rightDC := &dev_proto.Config{
		Id: dcs[0].GetId(),
	}

	mapFormfactor := make(map[dev_proto.Config_FormFactor]int)
	for _, c := range dcs {
		mapFormfactor[c.GetFormFactor()]++
	}
	n := 0
	for k, v := range mapFormfactor {
		if v > n {
			n = v
			rightDC.FormFactor = k
		}
	}

	mapGpuFamily := make(map[string]int)
	for _, c := range dcs {
		mapGpuFamily[c.GetGpuFamily()]++
	}
	n = 0
	for k, v := range mapGpuFamily {
		if v > n {
			n = v
			rightDC.GpuFamily = k
		}
	}

	mapGraphics := make(map[dev_proto.Config_Graphics]int)
	for _, c := range dcs {
		mapGraphics[c.GetGraphics()]++
	}
	n = 0
	for k, v := range mapGraphics {
		if v > n {
			n = v
			rightDC.Graphics = k
		}
	}

	mapPower := make(map[dev_proto.Config_PowerSupply]int)
	for _, c := range dcs {
		mapPower[c.GetPower()]++
	}
	n = 0
	for k, v := range mapPower {
		if v > n {
			n = v
			rightDC.Power = k
		}
	}

	mapStorage := make(map[dev_proto.Config_Storage]int)
	for _, c := range dcs {
		mapStorage[c.GetStorage()]++
	}
	n = 0
	for k, v := range mapStorage {
		if v > n {
			n = v
			rightDC.Storage = k
		}
	}

	mapArc := make(map[dev_proto.Config_Architecture]int)
	for _, c := range dcs {
		mapArc[c.GetCpu()]++
	}
	n = 0
	for k, v := range mapArc {
		if v > n {
			n = v
			rightDC.Cpu = k
		}
	}

	mapHF := make(map[dev_proto.Config_HardwareFeature]int)
	for _, c := range dcs {
		for _, hf := range c.GetHardwareFeatures() {
			mapHF[hf]++
		}
	}
	n = 0
	for k, v := range mapHF {
		if v*2 > len(dcs) {
			switch k {
			case dev_proto.Config_HARDWARE_FEATURE_BLUETOOTH:
				rightDC.HardwareFeatures = append(rightDC.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_BLUETOOTH)
			case dev_proto.Config_HARDWARE_FEATURE_FLASHROM:
				rightDC.HardwareFeatures = append(rightDC.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_FLASHROM)
			case dev_proto.Config_HARDWARE_FEATURE_HOTWORDING:
				rightDC.HardwareFeatures = append(rightDC.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_HOTWORDING)
			case dev_proto.Config_HARDWARE_FEATURE_INTERNAL_DISPLAY:
				rightDC.HardwareFeatures = append(rightDC.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_INTERNAL_DISPLAY)
			case dev_proto.Config_HARDWARE_FEATURE_LUCID_SLEEP:
				rightDC.HardwareFeatures = append(rightDC.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_LUCID_SLEEP)
			case dev_proto.Config_HARDWARE_FEATURE_WEBCAM:
				rightDC.HardwareFeatures = append(rightDC.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_WEBCAM)
			case dev_proto.Config_HARDWARE_FEATURE_STYLUS:
				rightDC.HardwareFeatures = append(rightDC.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_STYLUS)
			case dev_proto.Config_HARDWARE_FEATURE_TOUCHPAD:
				rightDC.HardwareFeatures = append(rightDC.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_TOUCHPAD)
			case dev_proto.Config_HARDWARE_FEATURE_TOUCHSCREEN:
				rightDC.HardwareFeatures = append(rightDC.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_TOUCHSCREEN)
			case dev_proto.Config_HARDWARE_FEATURE_DETACHABLE_KEYBOARD:
				rightDC.HardwareFeatures = append(rightDC.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_DETACHABLE_KEYBOARD)
			case dev_proto.Config_HARDWARE_FEATURE_FINGERPRINT:
				rightDC.HardwareFeatures = append(rightDC.HardwareFeatures, dev_proto.Config_HARDWARE_FEATURE_FINGERPRINT)
			default:
			}
		}
	}
	return rightDC
}
