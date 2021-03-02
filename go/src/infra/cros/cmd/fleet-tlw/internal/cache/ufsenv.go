// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"context"
	"fmt"
	"log"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	ufsmodels "infra/unifiedfleet/api/v1/models"

	"infra/cros/cmd/fleet-tlw/internal/ufs"
)

// NewUFSEnv creates an instance of Environment for caching services registered
// in UFS.
// It caches data to prevent frequent access to UFS. It updates cache regularly.
func NewUFSEnv(cli ufs.Client) (Environment, error) {
	e := &ufsEnv{cli: cli, ticker: time.NewTicker(time.Hour)}
	e.refreshSubnets()
	return e, nil
}

type ufsEnv struct {
	cli     ufs.Client
	mu      sync.Mutex
	ticker  *time.Ticker
	subnets []Subnet
}

func (e *ufsEnv) Subnets() []Subnet {
	select {
	case <-e.ticker.C:
		log.Printf("Time to refresh cached Subnets...")
		e.refreshSubnets()
	default:
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	s := make([]Subnet, len(e.subnets))
	copy(s, e.subnets)
	return s
}

func (e *ufsEnv) IsBackendHealthy(s string) bool {
	return true
}

func (e *ufsEnv) Close() error {
	e.ticker.Stop()
	return nil
}

func (e *ufsEnv) refreshSubnets() {
	s, err := e.cachingSubnets()
	if err != nil {
		log.Printf("UFSEnv: fallback to cached data due to refresh failure:%s", err)
		return
	}
	log.Printf("The new caching subnets from UFS: %#v", s)
	e.mu.Lock()
	defer e.mu.Unlock()
	e.subnets = s
}

func (e *ufsEnv) cachingSubnets() ([]Subnet, error) {
	cachingSvcs, err := e.cli.CachingServices(context.Background())
	if err != nil {
		return nil, err
	}
	var result []Subnet
	m := make(map[*net.IPNet][]string)
	for _, s := range cachingSvcs {
		if state := s.GetState(); state != ufsmodels.State_STATE_SERVING {
			continue
		}
		svc, subnet, err := backendInfo(s)
		if err != nil {
			return nil, err
		}
		m[subnet] = append(m[subnet], svc)
	}
	for k, v := range m {
		sort.Strings(v)
		result = append(result, Subnet{IPNet: k, Backends: v})
	}
	return result, nil
}

func backendInfo(s *ufsmodels.CachingService) (string, *net.IPNet, error) {
	subnet := s.GetServingSubnet()
	_, ipNet, err := net.ParseCIDR(subnet)
	if err != nil {
		return "", nil, fmt.Errorf("get cache backend info: %s", err)
	}
	// The name returned has a prefix of "cachingservice/".
	nameParts := strings.Split(s.GetName(), "/")
	if len(nameParts) != 2 {
		return "", nil, fmt.Errorf("get cache backend info: wrong format caching service name: %q", s.GetName())
	}
	port := strconv.Itoa(int(s.GetPort()))
	return fmt.Sprintf("http://%s", net.JoinHostPort(nameParts[1], port)), ipNet, nil

}
