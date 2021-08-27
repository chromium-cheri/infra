// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package labels

import (
	"strings"

	"infra/libs/skylab/inventory"
)

func init() {
	converters = append(converters, simInfoConverter)

	reverters = append(reverters, simInfoReverter)
}

func simInfoConverter(ls *inventory.SchedulableLabels) []string {
	var labels []string
	for _, v := range ls.GetSimInfo() {
		const plen = 4 // len("SIM_")
		sim_type := strings.ToLower(v.Type.String()[plen:])
		lv := "sim_type:" + sim_type
		labels = append(labels, lv)
		lv = "sim_iccid:" + sim_type + "," + strings.ToLower(v.GetIccid())
		labels = append(labels, lv)
		lv = "sim_pin:" + sim_type + "," + strings.ToLower(v.GetSimPin())
		labels = append(labels, lv)
		lv = "sim_puk:" + sim_type + "," + strings.ToLower(v.GetSimPuk())
		labels = append(labels, lv)
		lv = "sim_carrier_name:" + sim_type + "," + strings.ToLower(v.GetCarrierName().String()[plen:])
		labels = append(labels, lv)

	}
	return labels
}

func simInfoReverter(ls *inventory.SchedulableLabels, labels []string) []string {
	ls.SimInfo = nil
	for i := 0; i < len(labels); i++ {
		// Fix this
		labels = removeLabel(labels, 1)
		i--
	}
	return labels
}
