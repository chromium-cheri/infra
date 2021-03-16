// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"context"
	"fmt"
	"net"
	"strings"

	"google.golang.org/grpc/metadata"

	ufsmodels "infra/unifiedfleet/api/v1/models"
	ufspb "infra/unifiedfleet/api/v1/rpc"
)

type sshProxyServerEnv struct {
	subnets []Subnet
}

// NewSSHProxyServerEnv creates an instance of Environment for getting SSH Proxy
// server information.
func NewSSHProxyServerEnv() (Environment, error) {
	ctx := context.Background()
	md := metadata.Pairs("namespace", "os")
	ctx = metadata.NewOutgoingContext(ctx, md)
	client, err := ufspb.NewClient(
		ctx,
		ufspb.ServiceName("staging.ufs.api.cr.dev"),
		ufspb.ServiceAccountJSONPath("/creds/service_accounts/skylab-drone.json"),
		ufspb.UserAgent("fleet-tlw/3.0.0"),
	)
	if err != nil {
		return nil, fmt.Errorf("error getting UFS client: %s", err)
	}
	res, err := client.ListCachingServices(ctx, &ufspb.ListCachingServicesRequest{})
	if err != nil {
		return nil, fmt.Errorf("error getting caching backends: %s", err)
	}
	backends := res.GetCachingServices()
	s, err := getSubnets(backends)
	if err != nil {
		return nil, fmt.Errorf("err getting subnets from caching backends: %s", err)
	}
	return sshProxyServerEnv{subnets: s}, nil
}

func (e sshProxyServerEnv) Subnets() []Subnet {
	// Make a copy of 'e.subnets' to prevent being modifed by a caller.
	s := make([]Subnet, len(e.subnets))
	copy(s, e.subnets)
	return s
}

func (e sshProxyServerEnv) IsBackendHealthy(s string) bool {
	// Assume all backends are healthy.
	return true
}

func getSubnets(backends []*ufsmodels.CachingService) ([]Subnet, error) {
	info := make(map[string][]string)
	for _, bc := range backends {
		servingSubnet := bc.GetServingSubnet()
		splitName := strings.Split(bc.GetName(), "/")
		backendIP := splitName[len(splitName)-1]
		info[servingSubnet] = append(info[servingSubnet], backendIP)
	}
	// Register all subnets.
	var ss []Subnet
	for subnet, IPs := range info {
		_, ipNet, err := net.ParseCIDR(subnet)
		if err != nil {
			fmt.Printf("cannot parse subnet: %s", err)
		} else {
			ss = append(ss, Subnet{IPNet: ipNet, Backends: IPs})
		}
	}
	return ss, nil
}
