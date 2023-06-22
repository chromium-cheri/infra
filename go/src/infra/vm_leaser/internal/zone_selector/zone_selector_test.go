// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package zone_selector

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/chromiumos/config/go/test/api"

	"infra/vm_leaser/internal/constants"
)

func TestSelectZone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	Convey("Test SelectZone", t, func() {
		Convey("SelectZone - select random zone", func() {
			req := &api.LeaseVMRequest{
				HostReqs: &api.VMRequirements{
					GceImage: "test-image",
				},
			}
			z := SelectZone(ctx, req)
			allZones := []string{}
			for _, a := range constants.ChromeOSZones {
				for _, b := range a {
					allZones = append(allZones, b)
				}
			}
			So(allZones, ShouldContain, z)
		})
		Convey("SelectZone - zone provided; return zone", func() {
			req := &api.LeaseVMRequest{
				HostReqs: &api.VMRequirements{
					GceImage:  "test-image",
					GceRegion: "test-region",
				},
			}
			z := SelectZone(ctx, req)
			So(z, ShouldEqual, "test-region")
		})
	})
}
