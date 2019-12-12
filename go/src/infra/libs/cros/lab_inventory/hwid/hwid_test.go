// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package hwid

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"go.chromium.org/chromiumos/infra/proto/go/manufacturing"
	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/server/secrets"
	"go.chromium.org/luci/server/secrets/testsecrets"
)

var mockHwidJSON string = `
{
 "labels": [
  {
   "name": "variant",
   "value": "ampton"
  },
  {
   "name": "phase",
   "value": "PVT"
  },
  {
   "name": "touchscreen"
  }
 ],
 "possible_labels": [
  "sku",
  "phase",
  "touchscreen"
 ]
}
`

func TestGetManufacturingConfig(t *testing.T) {
	ctx := gaetesting.TestingContextWithAppID("go-test")
	ctx = secrets.Set(ctx, &testsecrets.Store{
		Secrets: map[string]secrets.Secret{
			hwidServerSecretKey: secrets.Secret{
				Current: []byte("hwid_server_key"),
			},
		},
	})

	Convey("Get manufacturing config", t, func() {
		Convey("Happy path", func() {
			mockHwidServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintln(w, mockHwidJSON)
			}))
			defer mockHwidServer.Close()
			hwidServerURL = mockHwidServer.URL + "/%s/%s/%s"

			config, err := GetManufacturingConfig(ctx, "AMPTON C3B-A2B-D2K-H9I-A2S")
			So(err, ShouldBeNil)
			So(config.DevicePhase, ShouldEqual, manufacturing.Config_PHASE_PVT)
		})

		Convey("Invaid key", func() {
			mockHwidServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintln(w, "bad key")
			}))
			defer mockHwidServer.Close()
			hwidServerURL = mockHwidServer.URL + "/%s/%s/%s"

			_, err := GetManufacturingConfig(ctx, "AMPTON C3B-A2B-D2K-H9I-A2S")
			So(err, ShouldNotBeNil)
			So(err.Error(), ShouldContainSubstring, "bad key")
		})
	})
}
