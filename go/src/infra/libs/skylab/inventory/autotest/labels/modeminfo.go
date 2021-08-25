// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package labels

import (
	"infra/libs/skylab/inventory"
)

func init() {
	converters = append(converters, ModemInfoConverter)

	reverters = append(reverters, ModemInfoReverter)
}

func ModemInfoConverter(ls *inventory.SchedulableLabels) []string {
	var modeminfo []string

	return modeminfo
}

func ModemInfoReverter(ls *inventory.SchedulableLabels, labels []string) []string {

	return labels
}
