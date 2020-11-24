// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package util

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/server/auth"
)

var serviceAccountCtxKey = "infra/appengine/rubber-stamper/internal/util/serviceAccount"

// SetupServiceAccountName get the app's service account name and save in the
// context.
func SetupServiceAccountName(ctx context.Context) (context.Context, error) {
	signer := auth.GetSigner(ctx)
	if signer == nil {
		return ctx, errors.New("failed to get the Signer instance representing the service")
	}
	info, err := signer.ServiceInfo(ctx)
	if err != nil {
		return ctx, err
	}
	sa := info.ServiceAccountName
	return context.WithValue(ctx, &serviceAccountCtxKey, sa), nil
}

// GetServiceAccountName returns the app's service account name.
func GetServiceAccountName(ctx context.Context) (string, error) {
	sa := ctx.Value(&serviceAccountCtxKey)
	if sa == nil {
		return "", errors.New("failed to get service account name")
	}
	return sa.(string), nil
}
