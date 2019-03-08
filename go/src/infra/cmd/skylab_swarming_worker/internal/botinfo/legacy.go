// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package botinfo

import (
	"encoding/json"
)

// botInfoLegacy is a lagcy format of BotInfo.
//
// TODO(crbug/939879) botInfoLegacy is a trampoline to migrate BotInfo caches
// to the new format. Once all drones have migrated to use the new format,
// delete botInfoLegacy.
type botInfoLegacy struct {
	HostState               HostState                 `json:"state"`
	ProvisionableLabels     provisionableLabelsLegacy `json:"provisionable_labels"`
	ProvisionableAttributes ProvisionableAttributes   `json:"provisionable_attributes"`
}

// provisionableLabelsLegacy stores provisionable labels for a bot and host in
// legacy format.
type provisionableLabelsLegacy map[string]string

// marshalLegacy returns the encoding of botInfoLegacy.
func marshalLegacy(legacy *botInfoLegacy) ([]byte, error) {
	return json.Marshal(legacy)
}

// unmarshalLegacy decodes BotInfo from the encoded data in legacy format.
func unmarshalLegacy(data []byte, bi *BotInfo) error {
	var legacy botInfoLegacy
	if err := json.Unmarshal(data, &legacy); err != nil {
		return err
	}
	bi.HostState = legacy.HostState
	bi.ProvisionableAttributes = legacy.ProvisionableAttributes
	if bi.ProvisionableAttributes == nil {
		bi.ProvisionableAttributes = make(map[string]string)
	}

	bi.ProvisionableLabels = make(map[string][]string)
	if legacy.ProvisionableLabels != nil {
		for k, v := range legacy.ProvisionableLabels {
			bi.ProvisionableLabels[k] = []string{v}
		}
	}
	return nil
}
