// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package userinput

import (
	"os"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
)

func TestGetRequestFromFiles(t *testing.T) {
	Convey("test happy path for getRequestFromFiles", t, func() {
		content := `host1;powerunit_hostname:host1-rpm1;powerunit_outlet:.A1;pool:fake_pool
host2;powerunit_hostname:host2-rpm1;powerunit_outlet:.A2`
		fname := "happy"
		p, err := writeTempFile([]byte(content), fname)
		So(err, ShouldBeNil)
		defer os.Remove(p)

		req, err := GetRequestFromFiles(p)
		So(err, ShouldBeNil)
		So(len(req.GetDutProperties()), ShouldEqual, 2)
		dps := req.GetDutProperties()
		dpHost1 := getDutPropertyByHostname(dps, "host1")
		So(dpHost1.GetPool(), ShouldEqual, "fake_pool")
		So(dpHost1.GetRpm().GetPowerunitHostname(), ShouldEqual, "host1-rpm1")
		So(dpHost1.GetRpm().GetPowerunitOutlet(), ShouldEqual, ".A1")

		dpHost2 := getDutPropertyByHostname(dps, "host2")
		So(dpHost2.GetPool(), ShouldEqual, "")
		So(dpHost2.GetRpm().GetPowerunitHostname(), ShouldEqual, "host2-rpm1")
		So(dpHost2.GetRpm().GetPowerunitOutlet(), ShouldEqual, ".A2")
	})

	Convey("test partial rpm for getRequestFromFiles", t, func() {
		content := `host1;powerunit_hostname:host1-rpm1`
		fname := "partial_rpm"
		p, err := writeTempFile([]byte(content), fname)
		So(err, ShouldBeNil)
		defer os.Remove(p)

		req, err := GetRequestFromFiles(p)
		So(err, ShouldBeNil)
		So(len(req.GetDutProperties()), ShouldEqual, 1)
		dps := req.GetDutProperties()
		dpHost1 := getDutPropertyByHostname(dps, "host1")
		So(dpHost1.GetPool(), ShouldEqual, "")
		So(dpHost1.GetRpm(), ShouldNotBeNil)
		So(dpHost1.GetRpm().GetPowerunitHostname(), ShouldEqual, "host1-rpm1")
		So(dpHost1.GetRpm().GetPowerunitOutlet(), ShouldEqual, "")
	})

	Convey("test partial rpm for getRequestFromFiles", t, func() {
		content := `host1;pool:fake_pool`
		fname := "empty_rpm"
		p, err := writeTempFile([]byte(content), fname)
		So(err, ShouldBeNil)
		defer os.Remove(p)

		req, err := GetRequestFromFiles(p)
		So(err, ShouldBeNil)
		So(len(req.GetDutProperties()), ShouldEqual, 1)
		dps := req.GetDutProperties()
		dpHost1 := getDutPropertyByHostname(dps, "host1")
		So(dpHost1.GetPool(), ShouldEqual, "fake_pool")
		So(dpHost1.GetRpm(), ShouldBeNil)
	})
}

func getDutPropertyByHostname(duts []*fleet.DutProperty, h string) *fleet.DutProperty {
	for _, d := range duts {
		if d.GetHostname() == h {
			return d
		}
	}
	return nil
}
