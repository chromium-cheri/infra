// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gs

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"go.chromium.org/luci/common/logging"

	"go.chromium.org/chromiumos/infra/proto/go/chromiumos"
	"go.chromium.org/chromiumos/infra/proto/go/device"
	sv "go.chromium.org/chromiumos/infra/proto/go/lab_platform"
	svdata "infra/libs/cros/stableversion/proto"
	svlib "infra/libs/cros/stableversion"
)

// ParseStatus the omaha stable version strings.
func (gsc *Client) ParseStatus(data []byte) ([]*sv.StableCrosVersion, error) {
	res := make([]*sv.StableCrosVersion, 0)
	var omahaDatas svdata.OmahaDatas
	if err := gsc.unmarshaller.Unmarshal(bytes.NewReader(data), &omahaDatas); err != nil {
		return nil, err
	}
	m := make(map[string]string)
	for _, od := range omahaDatas.GetOmahaData() {
		if validEntry(od) {
			b, v := parseEntry(od)
			ov, ok := m[b]
			if !ok {
				m[b] = v
			} else {
				cp, err := svlib.CompareCrOSVersions(v, ov)
				if err != nil && cp == 1 {
					m[b] = v
				}
			}
		}
	}
	for k, v := range m {
		res = append(res, makeCrOSSV(k, v))
	}
	return res, nil
}

// ParseMetadata parses the build metadata.
func (gsc *Client) ParseMetadata(ctx context.Context, data []byte) ([]*sv.StableFirmwareVersion, error) {
	var bm svdata.BuildMetadata
	logging.Debugf(ctx, "%v", string(data))
	if err := gsc.unmarshaller.Unmarshal(bytes.NewReader(data), &bm); err != nil {
		return nil, err
	}
	logging.Debugf(ctx, "%v", bm)
	res := make([]*sv.StableFirmwareVersion, 0)
	if bm.GetUnibuild() {
		for buildTarget, bm := range bm.GetBoardMetadata() {
			for model, mm := range bm.GetModels() {
				key := makeStableVersionKey(buildTarget, model)
				res = append(res, &sv.StableFirmwareVersion{
					Key:     key,
					Version: getFirmwareVersion(mm),
				})
			}
		}
	} else {
		for buildTarget, bm := range bm.GetBoardMetadata() {
			key := makeStableVersionKey(buildTarget, "")
			res = append(res, &sv.StableFirmwareVersion{
				Key:     key,
				Version: bm.GetMainFirmwareVersion(),
			})
		}
	}
	return res, nil
}

func validEntry(od *svdata.OmahaData) bool {
	return od.GetChannel() == "beta"
}

func parseEntry(od *svdata.OmahaData) (string, string) {
	b := correctBuildTarget(od.GetBoard().GetPublicCodename())
	v := fmt.Sprintf("R%d-%s", od.GetMilestone(), od.GetChromeOsVersion())
	return b, v

func makeCrOSSV(b, v string) *sv.StableCrosVersion {
	return &sv.StableCrosVersion{
		Key:     makeStableVersionKey(b, ""),
		Version: v,
	}
}

func correctBuildTarget(b string) string {
	return strings.Replace(b, "-", "_", -1)
}

func makeStableVersionKey(buildTarget, model string) *sv.StableVersionKey {
	return &sv.StableVersionKey{
		ModelId: &device.ModelId{
			Value: model,
		},
		BuildTarget: &chromiumos.BuildTarget{
			Name: buildTarget,
		},
	}
}

func getFirmwareVersion(mm *svdata.ModelMetadata) string {
	if mm.GetReadwriteFirmwareVersion() != "" {
		return mm.GetReadwriteFirmwareVersion()
	}
	return mm.GetReadonlyFirmwareVersion()
}
