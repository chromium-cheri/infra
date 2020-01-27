// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"

	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/router"
)

func setUserCurrent() router.Middleware {
	return func(ctx *router.Context, next router.Handler) {
		id := auth.CurrentIdentity(ctx.Context)
		switch id.Kind() {
		case identity.Anonymous:
			next(ctx)
			return
		case identity.User:
			email := id.Email()
			ctx.Context = context.WithValue(ctx.Context, userKey, &User{
				Email:    email,
				Identity: id,
			})
		default:
			ctx.Context = context.WithValue(ctx.Context, userKey, &User{
				Identity: id,
			})
		}
		ctx.Request = ctx.Request.WithContext(ctx.Context)
		next(ctx)
	}
}

type ctxKey int

var userKey ctxKey

// User represents authenticated user information.
type User struct {
	Email    string
	Identity identity.Identity
}

func userCurrent(ctx context.Context) *User {
	u, _ := ctx.Value(userKey).(*User)
	return u
}

func userLoginURL(ctx context.Context, reqpath string) (string, error) {
	return auth.LoginURL(ctx, reqpath)
}

func userLogoutURL(ctx context.Context, reqpath string) (string, error) {
	return auth.LogoutURL(ctx, reqpath)
}
