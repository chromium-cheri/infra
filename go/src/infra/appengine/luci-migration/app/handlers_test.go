// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/server/auth"
	"github.com/luci/luci-go/server/auth/authtest"
	"github.com/luci/luci-go/server/auth/identity"
	"github.com/luci/luci-go/server/router"

	. "github.com/smartystreets/goconvey/convey"
)

func TestHandlers(t *testing.T) {
	t.Parallel()

	Convey("requireGooglers", t, func() {
		nextCalled := false
		next := func(*router.Context) {
			nextCalled = true
		}

		rec := httptest.NewRecorder()
		ctx := func(id identity.Identity) *router.Context {
			return &router.Context{
				Context: auth.WithState(context.Background(), &authtest.FakeState{
					Identity: id,
				}),
				Request: httptest.NewRequest("GET", "/", nil),
				Writer:  rec,
			}
		}

		Convey("requires authentication", func() {
			requireGooglers(ctx(identity.AnonymousIdentity), next)
			So(nextCalled, ShouldBeFalse)
			So(rec.Result().StatusCode, ShouldEqual, http.StatusFound)
		})

		Convey("denies access to non-googlers", func() {
			requireGooglers(ctx("user:user@example.com"), next)
			So(nextCalled, ShouldBeFalse)
			So(rec.Result().StatusCode, ShouldEqual, http.StatusForbidden)
		})

		Convey("grants access to googlers", func() {
			requireGooglers(ctx("user:nodir@google.com"), next)
			So(nextCalled, ShouldBeTrue)
		})
	})
}
