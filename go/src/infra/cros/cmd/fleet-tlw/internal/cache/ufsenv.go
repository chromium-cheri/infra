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
)

const refreshInterval = time.Hour

// Client defines the UFS client operations.
// This interface is mainly for unit tests.
type Client interface {
	GetCachingServices(context.Context) ([]*ufsmodels.CachingService, error)
}

// NewUFSEnv creates an instance of Environment for caching services registered
// in UFS.
// It caches data to prevent frequent access to UFS. It updates cache regularly.
func NewUFSEnv(c Client) (Environment, error) {
	e := &ufsEnv{client: c, expire: time.Now().Add(refreshInterval)}
	if err := e.refreshSubnets(); err != nil {
		return nil, fmt.Errorf("NewUFSEnv: %s", err)
	}
	return e, nil
}

type ufsEnv struct {
	client   Client
	expireMu sync.Mutex
	expire   time.Time
	subnets  []Subnet
}

func (e *ufsEnv) Subnets() []Subnet {
	if e.isExpired() {
		if err := e.refreshSubnets(); err != nil {
			log.Printf("UFSEnv: fallback to cached data due to refresh failure: %s", err)
		}
	}
	return e.subnets
}

func (e *ufsEnv) IsBackendHealthy(s string) bool {
	return true
}

func (e *ufsEnv) isExpired() bool {
	e.expireMu.Lock()
	defer e.expireMu.Unlock()
	if n := time.Now(); n.After(e.expire) {
		e.expire = n.Add(refreshInterval)
		return true
	}
	return false
}

func (e *ufsEnv) refreshSubnets() error {
	// TODO (guocb): Figure out a way to force refresh (e.g. use signal).
	s, err := e.fetchCachingSubnets()
	if err != nil {
		return fmt.Errorf("refresh subnets: %s", err)
	}
	log.Printf("The new caching subnets from UFS: %#v", s)
	e.subnets = s
	return nil
}

// fetchCachingSubnets fetches caching services info from UFS and extract the
// data we need.
func (e *ufsEnv) fetchCachingSubnets() ([]Subnet, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cachingSvcs, err := e.client.GetCachingServices(ctx)
	if err != nil {
		return nil, err
	}
	var result []Subnet
	m := make(map[*net.IPNet][]string)
	for _, s := range cachingSvcs {
		if state := s.GetState(); state != ufsmodels.State_STATE_SERVING {
			continue
		}
		svc, subnet, err := extractBackendInfo(s)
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

// extractBackendInfo gets the caching service name (http://host:port) and the
// serving subnet from the data structure returned from UFS.
func extractBackendInfo(s *ufsmodels.CachingService) (string, *net.IPNet, error) {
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
