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

	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

var (
	nodeName               = os.Getenv("NODE_NAME")
	cacheSizeInGB          = os.Getenv("CACHE_SIZE_IN_GB")
	serviceAccountJSONPath = os.Getenv("SERVICE_ACCOUNT_JSON_PATH")
)

type nginxConfingurableData struct {
	Name          string
	Vip           string
	Port          int32
	Backup        bool
	CacheSizeInGB string
}

// getNginxConfingurableData returns nginx configuration data by querying the UFS.
func getNginxConfingurableData() *nginxConfingurableData {
	nodeIP := lookupHost(nodeName)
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
		// TODO(sanikak): Remove once inventory is pushed.
		fmt.Println("Substituting dummy data since UFS Caching Service isn't ready.")
		return &nginxConfingurableData{
			Name:          ufsUtil.AddPrefix(ufsUtil.CachingServiceCollection, nodeIP),
			Vip:           nodeIP,
			Port:          int32(30888),
			Backup:        false,
			CacheSizeInGB: cacheSizeInGB,
		}
	} else {
		return &nginxConfingurableData{
			Name:          res.GetName(),
			Vip:           nodeIP,
			Port:          res.GetPort(),
			Backup:        getIfBackupNode(nodeIP, res.GetPrimaryNode(), res.GetSecondaryNode()),
			CacheSizeInGB: cacheSizeInGB,
		}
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

// getIfBackupNode checks if the current node is a promary node or a seconday node.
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
