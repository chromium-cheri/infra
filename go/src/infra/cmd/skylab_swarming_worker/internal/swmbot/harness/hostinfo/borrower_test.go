// Copyright 2018 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hostinfo

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"infra/cmd/skylab_swarming_worker/internal/autotest/hostinfo"
	"infra/cmd/skylab_swarming_worker/internal/swmbot"
)

func TestCopyToProvisioningLabels(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	Convey("Copy values when close", t, func() {
		Convey("Do not copy if nothing both side have nothing", func() {
			bi := &swmbot.LocalState{
				ProvisionableLabels:     make(map[string]string),
				ProvisionableAttributes: make(map[string]string),
			}
			b := &Borrower{
				hostInfo: &hostinfo.HostInfo{
					Labels:     []string{},
					Attributes: make(map[string]string),
				},
				botInfo: bi,
			}
			So(bi.ProvisionableLabels, ShouldHaveLength, 0)
			b.Close(ctx)
			So(bi.ProvisionableLabels, ShouldHaveLength, 0)

			// e := Update(ctx, c, "host1", "repair_failed")
			// So(e, ShouldBeNil)
			// So(c.updateStateMap, ShouldHaveLength, 1)
			// So(c.updateStateMap["hosts/host1"], ShouldEqual, ufsProto.State_STATE_REPAIR_FAILED)
		})
		Convey("Set provisioning label when host-info provide info", func() {
			bi := &swmbot.LocalState{
				ProvisionableLabels:     make(map[string]string),
				ProvisionableAttributes: make(map[string]string),
			}
			b := &Borrower{
				hostInfo: &hostinfo.HostInfo{
					Labels:     []string{"cros-version:hi"},
					Attributes: make(map[string]string),
				},
				botInfo: bi,
			}
			So(bi.ProvisionableLabels, ShouldHaveLength, 0)
			b.Close(ctx)
			So(bi.ProvisionableLabels, ShouldHaveLength, 1)
			So(bi.ProvisionableLabels["cros-version"], ShouldEqual, "hi")
		})
		Convey("Update provisioning label when host-info provide info", func() {
			bi := &swmbot.LocalState{
				ProvisionableLabels: map[string]string{
					"cros-version": "hello",
				},
				ProvisionableAttributes: make(map[string]string),
			}
			b := &Borrower{
				hostInfo: &hostinfo.HostInfo{
					Labels:     []string{"cros-version:hi"},
					Attributes: make(map[string]string),
				},
				botInfo: bi,
			}
			So(bi.ProvisionableLabels, ShouldHaveLength, 1)
			So(bi.ProvisionableLabels["cros-version"], ShouldEqual, "hello")
			b.Close(ctx)
			So(bi.ProvisionableLabels, ShouldHaveLength, 1)
			So(bi.ProvisionableLabels["cros-version"], ShouldEqual, "hi")
		})
		Convey("Remove provision label when host-info does not have it", func() {
			bi := &swmbot.LocalState{
				ProvisionableLabels: map[string]string{
					"cros-version": "hi",
				},
				ProvisionableAttributes: make(map[string]string),
			}
			b := &Borrower{
				hostInfo: &hostinfo.HostInfo{
					Labels:     []string{},
					Attributes: make(map[string]string),
				},
				botInfo: bi,
			}
			So(bi.ProvisionableLabels, ShouldHaveLength, 1)
			b.Close(ctx)
			So(bi.ProvisionableLabels, ShouldHaveLength, 0)
		})
	})
}
