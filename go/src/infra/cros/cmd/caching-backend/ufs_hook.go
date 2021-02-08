// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command common-tls implements the shared high level test lab services (TLS) API.
// This depends on a separate implementation of the low level TLS wiring API.
package main

import (
	// "fmt"
	// "strconv"

	"context"
	"fmt"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	"net"
	"os"

	ufsUtil "infra/unifiedfleet/app/util"

	"go.chromium.org/luci/grpc/prpc"

	// "go.chromium.org/luci/common/cli"
	"infra/cmd/shivas/site"

	"go.chromium.org/luci/auth"
	"google.golang.org/grpc/metadata"
)

type nginxConfingurableData struct {
	Name          string
	Vip           string
	Port          int32
	Backup        bool
	CacheSizeInGB string
}

func getNginxConfingurableData() (*nginxConfingurableData, error) {
	nodeName := os.Getenv("NODE_NAME")
	cacheSizeInGB := os.Getenv("CACHE_SIZE_IN_GB")
	nodeIP := lookupHost(nodeName)
	ctx := context.Background()
	md := metadata.Pairs("namespace", "os")
	ctx = metadata.NewOutgoingContext(ctx, md)
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, site.DefaultAuthOptions)
	hc, err := a.Client()
	if err != nil {
		fmt.Println(err)
		panic("ufs_hook: Could not establish HTTP client.")
	}
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:    hc,
		Host: "ufs.api.cr.dev",
		Options: &prpc.Options{
			UserAgent: "caching-backend-service/6.X.X",
		},
	})
	res, err := ic.GetCachingService(ctx, &ufsAPI.GetCachingServiceRequest{
		Name: ufsUtil.AddPrefix(ufsUtil.CachingServiceCollection, nodeIP),
	})
	if err != nil {
		fmt.Println("Substituting dummy data since UFS Caching Service isn't ready.")
		return &nginxConfingurableData{
			Name:          ufsUtil.AddPrefix(ufsUtil.CachingServiceCollection, nodeIP),
			Vip:           nodeIP,
			Port:          int32(30888),
			Backup:        false,
			CacheSizeInGB: cacheSizeInGB,
		}, nil
	} else {
		return &nginxConfingurableData{
			Name:          res.GetName(),
			Vip:           nodeIP,
			Port:          res.GetPort(),
			Backup:        getIfBackupNode(nodeIP, res.GetPrimaryNode(), res.GetSecondaryNode()),
			CacheSizeInGB: cacheSizeInGB,
		}, nil
	}
}

// lookupHost is a helper function that looks up the IP address of the provided
// host by using the local resolver.
func lookupHost(hostname string) string {
	addrs, err := net.LookupHost(hostname)
	if err != nil {
		panic(err.Error())
	}
	if len(addrs) == 0 {
		panic(fmt.Sprintf("No IP addresses found for %s", hostname))
	}
	return addrs[0]
}

func getIfBackupNode(curNodeAddr, priNodeAddr, secNodeAddr string) bool {
	switch {
	case curNodeAddr == priNodeAddr:
		return false
	case curNodeAddr == secNodeAddr:
		return true
	default:
		panic(fmt.Sprintf("ufs_hook: Node %s is neither the primary nor the secondary", curNodeAddr))
	}
}
