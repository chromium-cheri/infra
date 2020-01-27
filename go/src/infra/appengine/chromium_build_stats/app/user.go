// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"

	"go.chromium.org/luci/server/auth"
)

func userLoginURL(ctx context.Context, reqpath string) (string, error) {
	return auth.LoginURL(ctx, reqpath)
}

func userLogoutURL(ctx context.Context, reqpath string) (string, error) {
	return auth.LogoutURL(ctx, reqpath)
}
