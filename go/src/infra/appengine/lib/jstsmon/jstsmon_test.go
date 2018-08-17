// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jstsmon

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/server/router"
)

func TestNewTSMonJSProxy(t *testing.T) {
	Convey("basic handling", t, func() {
		p := NewTSMonJSProxy("job_name")
		So(p, ShouldNotBeNil)

		Convey("empty POST request is bad", func() {
			c := gaetesting.TestingContext()
			w := httptest.NewRecorder()
			body := ""
			req, _ := http.NewRequest("POST", "/doesntmatter", strings.NewReader(body))
			ctx := &router.Context{
				Context: c,
				Writer:  w,
				Request: req,
			}
			p.RawHandler(ctx)
			So(w.Code, ShouldEqual, http.StatusBadRequest)
		})
	})

}
