// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicelabel

import (
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/wrapperspb"

	ufspb "infra/unifiedfleet/api/v1/models"
)

var noArcBoardMap = map[string]bool{
	"banjo":            true,
	"buddy":            true,
	"candy":            true,
	"dell":             true,
	"enguarde":         true,
	"expresso":         true,
	"falco":            true,
	"fizz-labstation":  true,
	"fizz-moblab":      true,
	"gale":             true,
	"gnawty":           true,
	"guado":            true,
	"guado_labstation": true,
	"heli":             true,
	"kip":              true,
	"link":             true,
	"monroe":           true,
	"ninja":            true,
	"nyan_big":         true,
	"nyan_blaze":       true,
	"nyan_kitty":       true,
	"orco":             true,
	"panther":          true,
	"peach_pit":        true,
	"peppy":            true,
	"quawks":           true,
	"rikku":            true,
	"sumo":             true,
	"swanky":           true,
	"tidus":            true,
	"tricky":           true,
	"veyron_jack":      true,
	"veyron_mickey":    true,
	"veyron_rialto":    true,
	"veyron_speedy":    true,
	"whirlwind":        true,
	"winky":            true,
	"zako":             true,
}

func applyArc(data *ufspb.ChromeOSDeviceData) (protoreflect.ProtoMessage, error) {
	_, ok := noArcBoardMap[data.GetMachine().GetChromeosMachine().GetBuildTarget()]
	arc := !ok
	return wrapperspb.Bool(arc), nil
}
