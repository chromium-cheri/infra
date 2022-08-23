// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/server/router"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGetAnalysisDetails(t *testing.T) {
	t.Parallel()
	c := memory.Use(context.Background())

	Convey("Test router requests correctly", t, func() {
		// Set up a test router to handle analysis details requests
		testRouter := router.New()
		testRouter.GET("/api/authState", nil, GetAuthState)
		get := func() *http.Response {
			request, err := http.NewRequestWithContext(c, "GET", "/api/authState", nil)
			So(err, ShouldBeNil)

			response := httptest.NewRecorder()
			testRouter.ServeHTTP(response, request)
			return response.Result()
		}

		Convey("Requests which do not have the same-origin are forbidden", func() {
			response := get()
			So(response.StatusCode, ShouldEqual, http.StatusForbidden)
		})
	})
}
