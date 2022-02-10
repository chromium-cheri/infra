// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"fmt"
	"hash/fnv"
	"log"
	"net"

	ufsapi "infra/unifiedfleet/api/v1/rpc"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func NewLocator() *Locator {
	return &Locator{
		subnets: newCachingSubnets(),
	}
}

// Locator caches locally caching servers' ip addresses and their corresponding subnets
type Locator struct {
	subnets *cachingSubnets
}

// FindCacheServer returns the ip address of a cache server mapped to a dut
func (l *Locator) FindCacheServer(dutName string, client ufsapi.FleetClient) (*labapi.IpEndpoint, error) {
	addr, err := lookupHost(dutName)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, fmt.Sprintf("FindCacheServer: lookup IP of %q: %s", dutName, err.Error()))
	}
	log.Printf("FindCacheServer: the IP of %q is %q", dutName, addr)

	subnets, err := l.subnets.GetSubnets(client)
	if err != nil {
		return nil, fmt.Errorf("get subnets: %s", err)
	}

	sn, err := findSubnet(addr, subnets)
	if err != nil {
		return nil, fmt.Errorf("get subnets: %s", err)
	}

	be := findBackend(sn, dutName)
	return &labapi.IpEndpoint{
		Address: be.ip,
		Port:    be.port,
	}, nil
}

func findSubnet(dutAddr string, subnets []Subnet) (Subnet, error) {
	ip := net.ParseIP(dutAddr)
	for _, s := range subnets {
		if s.IPNet.Contains(ip) {
			return s, nil
		}
	}
	return Subnet{}, fmt.Errorf("%q is not in any cache subnets (all subnets: %v)", dutAddr, subnets)
}

// findBackend finds one healthy backend from the current subnet according to
// the requested `hostname` using 'mod N' algorithm.
func findBackend(s Subnet, hostname string) address {
	return s.Backends[hash(hostname)%len(s.Backends)]
}

// hash returns integer hash value of the input string.
// We use the hash value to map to a backend according to a specified algorithm.
// We choose FNV hashing because we concern more on computation speed, not for
// cryptography.
func hash(s string) int {
	h := fnv.New32a()
	h.Write([]byte(s))
	return int(h.Sum32())
}
