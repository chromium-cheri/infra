// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"infra/libs/skylab/inventory"
	"strconv"
)

func init() {
	converters = append(converters, modeminfoConverter)
	reverters = append(reverters, modeminfoReverter)

}

func modeminfoConverter(dims Dimensions, ls *inventory.SchedulableLabels) {
	m := ls.GetModeminfo()

	if v := m.GetType(); v != inventory.ModemType_MODEM_TYPE_UNSPECIFIED {
		dims["label-modem_type"] = []string{v.String()}
	}

	if v := m.GetImei(); v != "" {
		dims["label-modem_imei"] = []string{v}
	}

	if v := m.GetSupportedBands(); v != "" {
		dims["label-modem_supported_bands"] = []string{v}
	}

	if v := m.GetSimCount(); v != 0 {
		dims["label-modem_sim_count"] = []string{strconv.Itoa(int(v))}
	}
}

func modeminfoReverter(ls *inventory.SchedulableLabels, d Dimensions) Dimensions {

	if ls.Modeminfo == nil {
		if _, ok := getLastStringValue(d, "label-modem_imei"); ok {
			ls.Modeminfo = inventory.NewModeminfo()
		}
	}
	m := ls.Modeminfo

	if v, ok := getLastStringValue(d, "label-modem_type"); ok {
		if p, ok := inventory.ModemType_value[v]; ok {
			mtype := inventory.ModemType(p)
			m.Type = &mtype
		}
		delete(d, "label-modem_type")
	}

	if v, ok := getLastStringValue(d, "label-modem_imei"); ok {
		m.Imei = &v
		delete(d, "label-modem_imei")
	}

	if v, ok := getLastStringValue(d, "label-modem_supported_bands"); ok {
		m.SupportedBands = &v
		delete(d, "label-modem_supported_bands")
	}

	if v, ok := getLastStringValue(d, "label-modem_sim_count"); ok {
		if c, err := strconv.ParseInt(v, 10, 32); err == nil {
			count := int32(c)
			m.SimCount = &count
		}
		delete(d, "label-modem_sim_count")
	}

	return d
}
