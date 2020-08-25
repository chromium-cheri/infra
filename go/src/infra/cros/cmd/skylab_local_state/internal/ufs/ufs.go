// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package ufs provides option t build connection to UFS service.
package ufs

import (
	"context"
	"os"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/lucictx"

	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

// prpcOptions is used for UFS PRPC clients.
var prpcOptions = &prpc.Options{
	UserAgent: "skylab_local_state/3.0.0",
}

// NewClient initialize and return new client to work with UFS service.
func NewClient(ctx context.Context, authFlags *authcli.Flags) (ufsAPI.FleetClient, error) {
	ufsService := os.Getenv("UFS_SERVICE")
	ufsService = "staging.ufs.api.cr.dev"
	if ufsService == "" {
		return nil, errors.Reason("Environment does not configured to provide UFS service path by UFS_SERVICE.").Err()
	}
	authOpts, err := authFlags.Options()
	if err != nil {
		return nil, errors.Annotate(err, "create new UFS client").Err()
	}
	authCtx, err := lucictx.SwitchLocalAccount(ctx, "system")
	if err == nil {
		// If there's a system account use it (the case of running on Swarming).
		// Otherwise default to user credentials (the local development case).
		ctx = authCtx
		authOpts.Method = auth.LUCIContextMethod
	}
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, authOpts)
	httpClient, err := a.Client()
	if err != nil {
		return nil, errors.Annotate(err, "create new UFS client").Err()
	}
	ufsClient := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       httpClient,
		Host:    ufsService,
		Options: prpcOptions,
	})
	return ufsClient, nil
}
