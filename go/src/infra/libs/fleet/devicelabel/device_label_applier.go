// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicelabel

import (
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/wrapperspb"

	ufspb "infra/unifiedfleet/api/v1/models"
	ufslabconfigpb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

var noArcBoardMap = map[string]bool{
	"fizz-labstation":  true,
	"guado_labstation": true,
}

func applyArc(data *ufspb.ChromeOSDeviceData) (protoreflect.ProtoMessage, error) {
	_, ok := noArcBoardMap[data.GetMachine().GetChromeosMachine().GetBuildTarget()]
	arc := !ok
	return wrapperspb.Bool(arc), nil
}

func applyAudioBeamforming(data *ufspb.ChromeOSDeviceData) (protoreflect.ProtoMessage, error) {
	s := data.GetDutState()
	return wrapperspb.String(s.GetAudioBeamforming()), nil
}

func applyAudioBox(data *ufspb.ChromeOSDeviceData) (protoreflect.ProtoMessage, error) {
	p := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	return wrapperspb.Bool(p.GetAudio().GetAudioBox()), nil
}

func applyAudioCable(data *ufspb.ChromeOSDeviceData) (protoreflect.ProtoMessage, error) {
	p := data.GetLabConfig().GetChromeosMachineLse().GetDeviceLse().GetDut().GetPeripherals()
	return wrapperspb.Bool(p.GetAudio().GetAudioCable()), nil
}

func applyAudioLoopbackDongle(data *ufspb.ChromeOSDeviceData) (protoreflect.ProtoMessage, error) {
	s := data.GetDutState()
	return wrapperspb.Bool(setDutStateHelper(s.GetAudioLoopbackDongle())), nil
}

func setDutStateHelper(ps ufslabconfigpb.PeripheralState) bool {
	if ps == ufslabconfigpb.PeripheralState_UNKNOWN || ps == ufslabconfigpb.PeripheralState_NOT_CONNECTED {
		return false
	}
	return true
}
