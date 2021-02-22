// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/grpc/metadata"

	models "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

// getCachingServiceFromUFS gets all caching services listed in the UFS.
func getCachingServices() ([]*models.CachingService, error) {
	ctx := context.Background()
	md := metadata.Pairs("namespace", "os")
	ctx = metadata.NewOutgoingContext(ctx, md)
	o := auth.Options{
		Method:                 auth.ServiceAccountMethod,
		ServiceAccountJSONPath: *serviceAccountJSONPath,
	}
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, o)
	hc, err := a.Client()
	if err != nil {
		return nil, fmt.Errorf("Could not establish HTTP client: %s", err)
	}
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:    hc,
		Host: *ufsService,
		Options: &prpc.Options{
			UserAgent: "caching-backend/3.0.0", // Any UserAgent with version below 3.0.0 is unsupported by UFS.
		},
	})
	res, err := ic.ListCachingServices(ctx, &ufsAPI.ListCachingServicesRequest{})
	if err != nil {
		return nil, fmt.Errorf("Query to UFS failed: %s", err)
	}
	return res.GetCachingServices(), nil
}
