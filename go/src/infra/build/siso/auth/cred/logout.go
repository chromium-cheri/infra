// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cred

import (
	"context"

	"go.chromium.org/luci/auth"
)

// AuthLogout logs out the current user.
func AuthLogout(ctx context.Context) error {
	return auth.NewAuthenticator(ctx, auth.SilentLogin, AuthOpts()).PurgeCredentialsCache()
}
