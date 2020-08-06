// Copyright 2020 he Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	// "net/http/httptest"
	"testing"

	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/common/logging/gologger"
	"google.golang.org/api/idtoken"

	. "github.com/smartystreets/goconvey/convey"
)

func TestIAPAuthenticator(t *testing.T) {
	t.Parallel()
	Convey("iap", t, func() {
		c := gaetesting.TestingContext()
		c = gologger.StdConfig.Use(c)

		// w := httptest.NewRecorder()

		Convey("uninitialized", func() {
			a := &IAPAuthMethod{}
			r := makeGetRequest()
			user, err := a.Authenticate(c, r)
			So(user, ShouldBeNil)
			So(err, ShouldEqual, ErrMissingJWTAssertionHeader)
		})
		Convey("invalid json jwt assertion header", func() {
			a := &IAPAuthMethod{}
			r := makeGetRequest()
			r.Header[IAPJWTAssertionHeader] = []string{"some invalid json"}

			user, err := a.Authenticate(c, r)
			So(user, ShouldBeNil)
			So(err, ShouldNotBeNil)
		})

		Convey("invalid jwt assertion header", func() {
			a := &IAPAuthMethod{
				NumericProjectID: "1234",
				AppID: "some-app-id",
			}
			r := makeGetRequest()
			jwtPayload := &idtoken.Payload{
				Issuer:   "",
				Audience: fmt.Sprintf("/projects/%s/apps/%s", a.NumericProjectID, a.AppID),
				Expires:  0,
				IssuedAt: 0,
				Subject:  "",
				Claims: map[string]interface{}{
					"email": "someemail@somedomain.com",
				},
			}
			payload, err := json.Marshal(jwtPayload)
			So(err, ShouldBeNil)
			header, err := json.Marshal(map[string]string{
				"alg": "",
				"typ": "",
				"kid": "",
			})
			So(err, ShouldBeNil)
			signature := []byte("bogus signature")
			//So(err, ShouldBeNil)

			jwtHeader := strings.Join([]string{
				base64.RawURLEncoding.EncodeToString(header),
				base64.RawURLEncoding.EncodeToString(payload),
				base64.RawURLEncoding.EncodeToString(signature),
			}, ".")
			fmt.Printf("jwtHeader: %s\n", jwtHeader)
			r.Header[IAPJWTAssertionHeader] = []string{string(jwtHeader)}

			user, err := a.Authenticate(c, r)
			So(err, ShouldBeNil)
			So(user, ShouldNotBeNil)
		})

	})

}

func makeGetRequest() *http.Request {
	req, _ := http.NewRequest("GET", "/doesntmatter", nil)
	return req
}
