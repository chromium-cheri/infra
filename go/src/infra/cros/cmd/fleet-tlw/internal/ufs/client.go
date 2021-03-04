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

// Client is a wrapper of a UFS client.
type Client struct {
	client ufsapi.FleetClient
}

// NewClient creates a new Client instance to access UFS.
// ufsService is the domain name of UFS, e.g. "ufs.api.cr.dev".
// svcAcctJSONPath is the path of the service account in JSON format.
func NewClient(ctx context.Context, ufsService, svcAcctJSONPath string) (*Client, error) {
	md := metadata.Pairs("namespace", "os")
	ctx = metadata.NewOutgoingContext(ctx, md)
	o := auth.Options{
		Method:                 auth.ServiceAccountMethod,
		ServiceAccountJSONPath: svcAcctJSONPath,
	}
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, o)
	hc, err := a.Client()
	if err != nil {
		return nil, fmt.Errorf("new UFS client: could not establish HTTP client: %s", err)
	}
	return &Client{client: ufsapi.NewFleetPRPCClient(&prpc.Client{
		C:    hc,
		Host: ufsService,
		Options: &prpc.Options{
			UserAgent: "fleet-tlw/3.0.0", // Any UserAgent with version below 3.0.0 is unsupported by UFS.
		},
	})}, nil
}

// GetCachingServices queries UFS to get caching services data.
func (c Client) GetCachingServices(ctx context.Context) ([]*ufsmodels.CachingService, error) {
	res, err := c.client.ListCachingServices(ctx, &ufsapi.ListCachingServicesRequest{})
	if err != nil {
		return nil, fmt.Errorf("query to UFS failed: %s", err)
	}
	return res.GetCachingServices(), nil
}
