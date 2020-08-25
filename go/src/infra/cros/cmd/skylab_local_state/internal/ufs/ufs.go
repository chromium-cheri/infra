// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package ufs provides option t build connection to UFS service.
package ufs

import (
	"context"
	"os"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmdsupport/cmdlib"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

// prpcOptions is used for UFS PRPC clients.
var prpcOptions = &prpc.Options{
	UserAgent: "skylab_local_state/3.0.0",
}

// NewClient initialize and return new client to work with UFS service.
func NewClient(ctx context.Context, authFlags *authcli.Flags) (ufsAPI.FleetClient, error) {
	hc, err := cmdlib.NewHTTPClient(ctx, authFlags)
	if err != nil {
		return nil, err
	}
	ufsService := os.Getenv("UFS_SERVICE")
	ufsClient := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    ufsService,
		Options: prpcOptions,
	})
	return ufsClient, nil
}
