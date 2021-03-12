// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sshproxyenv

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os/exec"

	"infra/cros/cmd/fleet-tlw/internal/backend"
	"infra/cros/cmd/fleet-tlw/internal/ufs"
)

type sshProxyServerEnv struct {
	subnets []backend.Subnet
}

// NewSSHProxyServerEnv creates an instance of Environment for devserver based
// caching.
func NewSSHProxyServerEnv() (backend.Environment, error) {
	ctx := context.Background()
	svcAccJSONPath := "/creds/service_accounts/skylab-drone.json"
	ufsClient, err := ufs.NewClient(ctx, svcAccJSONPath)
	if err != nil {
		return nil, fmt.Errorf("error getting ufs client: %s", err)
	}
	backends, err := ufs.GetCachingServices(ctx, ufsClient)
	if err != nil {
		return nil, fmt.Errorf("error getting caching backends: %s", err)
	}
	s, err := getSubnets(backends)
	if err != nil {
		return nil, fmt.Errorf("err getting subnets from caching backends: %s", err)
	}
	return sshProxyServerEnv{subnets: s}, nil
}

func (e sshProxyServerEnv) Subnets() []backend.Subnet {
	// Make a copy of 'e.subnets' to prevent being modifed by a caller.
	s := make([]backend.Subnet, len(e.subnets))
	copy(s, e.subnets)
	return s
}

func (e sshProxyServerEnv) IsBackendHealthy(s string) (bool, error) {
	// Assume backend is healthy as long as it responds.
	u, err := url.Parse(s)
	if err != nil {
		return nil, err
	}
	host, _, _ := net.SplitHostPort(u.Host)
	err := exec.Command("ssh", host, "curl", s).Run()
	return err == nil, nil
}

func getSubnets(backends []*ufsmodels.CachingService) ([]backend.Subnet, error) {
	var info map[string][]string
	for bc := range backends {
		servingSubnet := bc.GetServingSubnet()
		backendIP := bc.GetName()
		info[servingSubnet] = append(info[servingSubnet], backendIP)
	}
	// Register all subnets.
	var ss []backend.Subnet
	for subnet, IPs := range info {
		_, ipNet, err := net.ParseCIDR(s)
		if err != nil {
			return nil, fmt.Errorf("cannot parse subnet: %s", err)
		}
		ss = append(ss, backend.Subnet{IPNet: ipNet, Backends: IPs})
	}
	return ss, nil
}
