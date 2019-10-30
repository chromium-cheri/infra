// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gs

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	sv "go.chromium.org/chromiumos/infra/proto/go/lab_platform"
	"go.chromium.org/luci/common/logging"
	"infra/cmd/stable_version2/internal/utils"
	svlib "infra/libs/cros/stableversion"
	svdata "infra/libs/cros/stableversion/proto"
)

// ParseOmahaStatus the omaha stable version strings.
func (gsc *Client) ParseOmahaStatus(ctx context.Context, data []byte) ([]*sv.StableCrosVersion, error) {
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
				if err != nil {
					logging.Debugf(ctx, "invalid cros version: %s, %s", v, ov)
					continue
				}
				if cp == 1 {
					m[b] = v
				}
			}
		}
	}
	for k, v := range m {
		res = append(res, utils.MakeCrOSSV(k, v))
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
}

func correctBuildTarget(b string) string {
	return strings.Replace(b, "-", "_", -1)
}
