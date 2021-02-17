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

// getCachingServiceFromUFS gets relevant caching service information from UFS.
func getCachingServiceFromUFS() (*models.CachingService, error) {
	ctx := context.Background()
	md := metadata.Pairs("namespace", "os")
	ctx = metadata.NewOutgoingContext(ctx, md)
	o := auth.Options{
		Method:                 auth.ServiceAccountMethod,
		ServiceAccountJSONPath: serviceAccountJSONPath,
	}
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, o)
	hc, err := a.Client()
	if err != nil {
		return nil, fmt.Errorf("Could not establish HTTP client: %s", err)
	}
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:    hc,
		Host: ufsService,
		Options: &prpc.Options{
			UserAgent: "caching-backend/3.0.0", // Any UserAgent with version below 3.0.0 is unsupported by UFS.
		},
	})
	res, err := ic.ListCachingServices(ctx, &ufsAPI.ListCachingServicesRequest{})
	if err != nil {
		return nil, fmt.Errorf("Query to UFS failed: %s", err)
	}
	services := res.GetCachingServices()
	for _, service := range services {
		switch {
		case nodeIP == service.GetPrimaryNode():
			return service, nil
		case nodeIP == service.GetSecondaryNode():
			return service, nil
		default:
		}
	}
	fmt.Println("Could not locate caching service for this node in ufs")
	return nil, nil
}
