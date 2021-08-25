// Copyright 2021 The Chromium OS Authors. All rights reserved.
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
	for _, v := range ls.GetModemInfo() {
		appendDim(dims, "label-modeminfo", v.Type.String())
	}
}

func modemInfoReverter(ls *inventory.SchedulableLabels, d Dimensions) Dimensions {
	ls.Licenses = make([]*inventory.ModemInfo, len(d["label-modeminfo"]))
	for i, v := range d["label-modeminfo"] {
		l := inventory.NewModemInfo()
		if p, ok := inventory.ModemInfo_ModemType_value[v]; ok {
			// Add ocde here
		}
		//ls.Licenses[i] = l
	}
	delete(d, "label-modeminfo")
	return d
}
