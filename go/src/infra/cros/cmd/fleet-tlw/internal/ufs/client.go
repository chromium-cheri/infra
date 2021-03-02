// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ufs

import (
	"context"
	"fmt"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/grpc/metadata"

	ufsmodels "infra/unifiedfleet/api/v1/models"
	ufsapi "infra/unifiedfleet/api/v1/rpc"
)

// Client defines the UFS client operations.
// This interface is mainly for unit tests.
type Client interface {
	CachingServices(context.Context) ([]*ufsmodels.CachingService, error)
}

type realClient struct {
	client ufsapi.FleetClient
}

// NewClient creates a new Client instance to access UFS.
func NewClient(ctx context.Context, ufsService, svcAcct string) (Client, error) {
	md := metadata.Pairs("namespace", "os")
	ctx = metadata.NewOutgoingContext(ctx, md)
	o := auth.Options{
		Method:                 auth.ServiceAccountMethod,
		ServiceAccountJSONPath: svcAcct,
	}
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, o)
	hc, err := a.Client()
	if err != nil {
		return nil, fmt.Errorf("new UFS client: could not establish HTTP client: %s", err)
	}
	return &realClient{client: ufsapi.NewFleetPRPCClient(&prpc.Client{
		C:    hc,
		Host: ufsService,
		Options: &prpc.Options{
			UserAgent: "fleet-tlw/3.0.0", // Any UserAgent with version below 3.0.0 is unsupported by UFS.
		},
	})}, nil
}

// CachingServices queries UFS to get caching services data.
func (c realClient) CachingServices(ctx context.Context) ([]*ufsmodels.CachingService, error) {
	res, err := c.client.ListCachingServices(ctx, &ufsapi.ListCachingServicesRequest{})
	if err != nil {
		return nil, fmt.Errorf("query to UFS failed: %s", err)
	}
	return res.GetCachingServices(), nil
}
