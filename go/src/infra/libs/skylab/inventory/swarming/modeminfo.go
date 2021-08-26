// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"infra/libs/skylab/inventory"
)

func init() {
	converters = append(converters, modemInfoConverter)
	reverters = append(reverters, modemInfoReverter)
}

func modemInfoConverter(dims Dimensions, ls *inventory.SchedulableLabels) {
	if v := ls.GetModeminfo(); v != nil {
		dims["label-modeminfo_type"] = []string{v.GetType().String()}
		dims["label-modeminfo_imei"] = []string{v.GetImei()}
		dims["label-modeminfo_bands"] = []string{v.GetSupportedBands()}
	}
}

func modemInfoReverter(ls *inventory.SchedulableLabels, d Dimensions) Dimensions {
	if v, ok := getLastStringValue(d, "label-modeminfo_type"); ok {
		if p, ok := inventory.ModemType_value[v]; ok {
			*ls.Modeminfo.Type = inventory.ModemType(p)
		}
		delete(d, "label-modeminfo_type")
	}
	if v, ok := getLastStringValue(d, "label-modeminfo_imei"); ok {
		*ls.Modeminfo.Imei = v
		delete(d, "label-modeminfo_imei")
	}
	if v, ok := getLastStringValue(d, "label-modeminfo_bands"); ok {
		*ls.Modeminfo.SupportedBands = v
		delete(d, "label-modeminfo_bands")
	}
	return d
}
