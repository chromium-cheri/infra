// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"net"
	"os"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/grpc/metadata"

	models "infra/unifiedfleet/api/v1/models"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

var (
	serviceAccountJSONPath = os.Getenv("SERVICE_ACCOUNT_JSON_PATH")
	ufsService             = os.Getenv("UFS_SERVICE")
)

func getCachingServiceFromUFS() (string, *models.CachingService) {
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
		panic(fmt.Sprintf("Could not establish HTTP client: %s", err))
	}
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:    hc,
		Host: ufsService,
		Options: &prpc.Options{
			UserAgent: "caching-backend-service/6.X.X",
		},
	})
	res, err := ic.ListCachingServices(ctx, &ufsAPI.ListCachingServicesRequest{})
	if err != nil {
		panic(fmt.Sprintf("Query to UFS failed: %s", err))
	}
	return pickService(res.GetCachingServices())
}

func pickService(services []*models.CachingService) (string, *models.CachingService) {
	currAddrs := lookupHost()
	for _, service := range services {
		for _, currAddr := range currAddrs {
			switch {
			case currAddr == service.GetPrimaryNode():
				return currAddr, service
			case currAddr == service.GetSecondaryNode():
				return currAddr, service
			default:
			}
		}
	}
	panic("Could not locate caching service for this node in UFS.")
}

// lookupHost is a helper function that looks up the IP address of the host.
func lookupHost() []string {
	var addrs []string
	tt, err := net.Interfaces()
	if err != nil {
		panic(err)
	}
	for _, t := range tt {
		aa, err := t.Addrs()
		if err != nil {
			panic(err)
		}
		for _, a := range aa {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			v4 := ipnet.IP.To4()
			if v4 == nil || v4[0] == 127 { // loopback address
				continue
			}
			addrs = append(addrs, v4.String())
		}
	}
	return addrs
}
