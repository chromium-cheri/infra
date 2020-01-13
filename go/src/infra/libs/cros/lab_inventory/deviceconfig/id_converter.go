// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package deviceconfig

import (
	"github.com/golang/protobuf/proto"

	"go.chromium.org/chromiumos/infra/proto/go/device"
)

// BoardToPlatformMap refers to the mapping from autotest board to device reference board:
// https://docs.google.com/spreadsheets/d/1R6ycgnIJnoSWVpN9pVvnrPUacady-vYFkjMrW-pHZ9c/edit#gid=0
// Current DUTs' boards and models are not 1:1 matched to platforms and models in device config.
// BoardToPlatformMap and ModelMap are used temporarily to do the mapping, so that no duts will
// skip device config retrieval.
var BoardToPlatformMap = map[string]string{
	"cave":                    "glados",
	"caroline":                "glados",
	"chell":                   "glados",
	"caroline-ndktranslation": "glados",
	"auron_yuna":              "auron",
	"auron_paine":             "auron",
	"samus":                   "auron",
	"banon":                   "strago",
	"setzer":                  "strago",
	"relm":                    "strago",
	"sabin":                   "strago",
	"kefka":                   "strago",
	"terra":                   "strago",
	"edgar":                   "strago",
	"cyan":                    "strago",
	"wizpig":                  "strago",
	"ultima":                  "strago",
	"reks":                    "strago",
	"celes":                   "strago",
	"bob":                     "gru",
	"kevin":                   "gru",
	"kip":                     "rambi",
	"heli":                    "rambi",
	"quawks":                  "rambi",
	"gnawty":                  "rambi",
	"ninja":                   "rambi",
	"banjo":                   "rambi",
	"winky":                   "rambi",
	"candy":                   "rambi",
	"enguarde":                "rambi",
	"swanky":                  "rambi",
	"sumo":                    "rambi",
	"squawks":                 "rambi",
	"orco":                    "rambi",
	"snappy":                  "reef",
	"sand":                    "reef",
	"pyro":                    "reef",
	"veyron_jaq":              "veyron_pinky",
	"veyron_minnie":           "veyron_pinky",
	"veyron_speedy":           "veyron_pinky",
	"veyron_tiger":            "veyron_pinky",
	"veyron_jerry":            "veyron_pinky",
	"veyron_rialto":           "veyron_pinky",
	"veyron_mighty":           "veyron_pinky",
	"veyron_mickey":           "veyron_pinky",
	"veyron_fievel":           "veyron_pinky",
	"peppy":                   "slippy",
	"monroe":                  "beltino",
	"zako":                    "beltino",
	"panther":                 "beltino",
	"tricky":                  "beltino",
	"nyan_big":                "nyan",
	"nyan_blaze":              "nyan",
	"nyan_kitty":              "nyan",
	"falco_li":                "slippy",
	"falco":                   "slippy",
	"elm":                     "oak",
	"hana":                    "oak",
	"guado-kernelnext":        "guado",
}

// ModelMap refers to the mapping from autotest model to device model:
// https://docs.google.com/spreadsheets/d/1R6ycgnIJnoSWVpN9pVvnrPUacady-vYFkjMrW-pHZ9c/edit#gid=0
var ModelMap = map[string]string{
	"falco_li":         "falco",
	"guado-kernelnext": "guado",
	"arcada_signed":    "arcada",
	"sarien_signed":    "sarien",
}

// GetValidPlatform maps some autotest boards to valid device config platform values.
func GetValidPlatform(platform string) string {
	if mapped, ok := BoardToPlatformMap[platform]; ok {
		return mapped
	}
	return platform
}

// GetValidModel maps some autotest models to valid device config model values.
func GetValidModel(model string) string {
	if mapped, ok := ModelMap[model]; ok {
		return mapped
	}
	return model
}

// ConvertValidDeviceConfigID maps existing device config ID from autotest to valid one.
func ConvertValidDeviceConfigID(dcID *device.ConfigId) *device.ConfigId {
	newID := proto.Clone(dcID).(*device.ConfigId)
	oldPlatform := dcID.GetPlatformId().GetValue()
	if oldPlatform != "" {
		newID.PlatformId.Value = GetValidPlatform(oldPlatform)
	}
	oldModel := dcID.GetModelId().GetValue()
	if oldModel != "" {
		newID.ModelId.Value = GetValidModel(oldModel)
	}
	return newID
}
