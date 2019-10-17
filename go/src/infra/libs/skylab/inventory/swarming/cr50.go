// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"fmt"
	"infra/libs/skylab/inventory"
)

func init() {
	converters = append(converters, cr50Converter)
	reverters = append(reverters, cr50Reverter)
}

func cr50Converter(dims Dimensions, ls *inventory.SchedulableLabels) {
	if v := ls.GetCr50Phase(); v != inventory.SchedulableLabels_CR50_PHASE_INVALID {
		dims["label-cr50_phase"] = []string{v.String()}
	}
	if v := ls.GetCr50RoKeyid(); v != "" {
		dims["label-cr50_ro_keyid"] = []string{v}
	}
	if v := ls.GetCr50RoVersionMajor(); v != 0 {
		dims["label-cr50_ro_version_major"] = []string{fmt.Sprintf("%d", v)}
	}
	if v := ls.GetCr50RoVersionMinor(); v != 0 {
		dims["label-cr50_ro_version_minor"] = []string{fmt.Sprintf("%d", v)}
	}
	if v := ls.GetCr50RoVersionRev(); v != 0 {
		dims["label-cr50_ro_version_rev"] = []string{fmt.Sprintf("%d", v)}
	}
	if v := ls.GetCr50RwKeyid(); v != "" {
		dims["label-cr50_rw_keyid"] = []string{v}
	}
	if v := ls.GetCr50RwVersionMajor(); v != 0 {
		dims["label-cr50_rw_version_major"] = []string{fmt.Sprintf("%d", v)}
	}
	if v := ls.GetCr50RwVersionMinor(); v != 0 {
		dims["label-cr50_rw_version_minor"] = []string{fmt.Sprintf("%d", v)}
	}
	if v := ls.GetCr50RwVersionRev(); v != 0 {
		dims["label-cr50_rw_version_rev"] = []string{fmt.Sprintf("%d", v)}
	}
	if v := ls.GetCr50VersionMajor(); v != 0 {
		dims["label-cr50_version_major"] = []string{fmt.Sprintf("%d", v)}
	}
	if v := ls.GetCr50VersionMinor(); v != 0 {
		dims["label-cr50_version_minor"] = []string{fmt.Sprintf("%d", v)}
	}
	if v := ls.GetCr50VersionRev(); v != 0 {
		dims["label-cr50_version_rev"] = []string{fmt.Sprintf("%d", v)}
	}
}

func cr50Reverter(ls *inventory.SchedulableLabels, d Dimensions) Dimensions {
	if v, ok := getLastStringValue(d, "label-cr50_phase"); ok {
		if cr50, ok := inventory.SchedulableLabels_CR50_Phase_value[v]; ok {
			*ls.Cr50Phase = inventory.SchedulableLabels_CR50_Phase(cr50)
		}
		delete(d, "label-cr50_phase")
	}
	if v, ok := getLastStringValue(d, "label-cr50_ro_keyid"); ok {
		*ls.Cr50RoKeyid = v
		delete(d, "label-cr50_ro_keyid")
	}
	if v, ok := getLastStringValue(d, "label-cr50_ro_version_major"); ok {
		var value int32
		if _, err := fmt.Sscanf(v, "%d", &value); err == nil {
			ls.Cr50RoVersionMajor = &value
		}
		delete(d, "label-cr50_ro_version_major")
	}
	if v, ok := getLastStringValue(d, "label-cr50_ro_version_minor"); ok {
		var value int32
		if _, err := fmt.Sscanf(v, "%d", &value); err == nil {
			ls.Cr50RoVersionMinor = &value
		}
		delete(d, "label-cr50_ro_version_minor")
	}
	if v, ok := getLastStringValue(d, "label-cr50_ro_version_rev"); ok {
		var value int32
		if _, err := fmt.Sscanf(v, "%d", &value); err == nil {
			ls.Cr50RoVersionRev = &value
		}
		delete(d, "label-cr50_ro_version_rev")
	}
	if v, ok := getLastStringValue(d, "label-cr50_rw_keyid"); ok {
		*ls.Cr50RwKeyid = v
		delete(d, "label-cr50_rw_keyid")
	}
	if v, ok := getLastStringValue(d, "label-cr50_rw_version_major"); ok {
		var value int32
		if _, err := fmt.Sscanf(v, "%d", &value); err == nil {
			ls.Cr50RwVersionMajor = &value
		}
		delete(d, "label-cr50_rw_version_major")
	}
	if v, ok := getLastStringValue(d, "label-cr50_rw_version_minor"); ok {
		var value int32
		if _, err := fmt.Sscanf(v, "%d", &value); err == nil {
			ls.Cr50RwVersionMinor = &value
		}
		delete(d, "label-cr50_rw_version_minor")
	}
	if v, ok := getLastStringValue(d, "label-cr50_rw_version_rev"); ok {
		var value int32
		if _, err := fmt.Sscanf(v, "%d", &value); err == nil {
			ls.Cr50RwVersionRev = &value
		}
		delete(d, "label-cr50_rw_version_rev")
	}
	if v, ok := getLastStringValue(d, "label-cr50_version_major"); ok {
		var value int32
		if _, err := fmt.Sscanf(v, "%d", &value); err == nil {
			ls.Cr50VersionMajor = &value
		}
		delete(d, "label-cr50_version_major")
	}
	if v, ok := getLastStringValue(d, "label-cr50_version_minor"); ok {
		var value int32
		if _, err := fmt.Sscanf(v, "%d", &value); err == nil {
			ls.Cr50VersionMinor = &value
		}
		delete(d, "label-cr50_version_minor")
	}
	if v, ok := getLastStringValue(d, "label-cr50_version_rev"); ok {
		var value int32
		if _, err := fmt.Sscanf(v, "%d", &value); err == nil {
			ls.Cr50VersionRev = &value
		}
		delete(d, "label-cr50_version_rev")
	}
	return d
}
