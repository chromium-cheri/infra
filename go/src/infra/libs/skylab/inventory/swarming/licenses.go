// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"infra/libs/skylab/inventory"
)

func init() {
	converters = append(converters, licensesConverter)
	reverters = append(reverters, licensesReverter)

}

func licensesConverter(dims Dimensions, ls *inventory.SchedulableLabels) {
	for _, v := range ls.GetLicenses() {
		appendDim(dims, "label-license", v.String())
	}
}

func licensesReverter(ls *inventory.SchedulableLabels, d Dimensions) Dimensions {
	ls.Licenses = make([]inventory.LicenseType, len(d["label-license"]))
	for i, v := range d["label-license"] {
		if p, ok := inventory.LicenseType_value[v]; ok {
			ls.Licenses[i] = inventory.LicenseType(p)
		}
	}
	delete(d, "label-license")
	return d
}
