// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/server/router"
	"go.chromium.org/luci/server/templates"

	"infra/tricium/appengine/common/triciumtest"
)

func TestReportPageHandler(t *testing.T) {
	Convey("Test Environment", t, func() {
		ctx := triciumtest.Context()

		withTestingContext := func(c *router.Context, next router.Handler) {
			c.Context = ctx
			next(c)
		}

		r := router.New()
		contents := "<html>page contents</html>"
		mw := router.NewMiddlewareChain(withTestingContext)
		mw = mw.Extend(templates.WithTemplates(&templates.Bundle{
			Loader: templates.AssetsLoader(map[string]string{
				"pages/report.html": contents,
			}),
		}))
		r.GET("/report", mw, reportPageHandler)
		srv := httptest.NewServer(r)
		client := &http.Client{}

		Convey("Successful request", func() {
			resp, err := client.Get(srv.URL + "/report")
			So(err, ShouldBeNil)
			defer resp.Body.Close()
			b, err := ioutil.ReadAll(resp.Body)
			So(err, ShouldBeNil)
			So(string(b), ShouldEqual, contents)
		})
	})
}
