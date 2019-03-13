// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package worker

import (
	"testing"

	"infra/cmd/skylab/internal/site"
)

func TestFinalizeWithEnv(t *testing.T) {
	c := Command{}
	const service = "sirius.appspot.com"
	e := site.Environment{
		AdminService: service,
		LogDogHost:   "luci-logdog.appspot.com",
		LUCIProject:  "chromeos",
	}
	c.Finalize(staticUUID("uuid"), Env(e))
	if c.AdminService != service {
		t.Errorf("AdminService = %#v; want %#v", c.AdminService, service)
	}
	const wantURL = "logdog://luci-logdog.appspot.com/chromeos/skylab/uuid/+/annotations"
	if c.LogdogAnnotationURL != wantURL {
		t.Errorf("LogdogAnnotationURL = %#v; want %#v", c.LogdogAnnotationURL, wantURL)
	}
}
