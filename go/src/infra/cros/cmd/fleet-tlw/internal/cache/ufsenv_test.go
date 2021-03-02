// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	ufsmodels "infra/unifiedfleet/api/v1/models"
)

type fakeUFSClient struct {
	svcs []*ufsmodels.CachingService
}

func (c fakeUFSClient) GetCachingServices(context.Context) ([]*ufsmodels.CachingService, error) {
	return c.svcs, nil
}

var _ Client = fakeUFSClient{}

func TestSubnets_refresh(t *testing.T) {
	t.Parallel()

	c := &fakeUFSClient{svcs: []*ufsmodels.CachingService{
		{
			Name:          "cachingservice/1.1.1.1",
			Port:          8001,
			ServingSubnet: "1.1.1.1/24",
			State:         ufsmodels.State_STATE_SERVING,
		},
	}}
	env, err := NewUFSEnv(c)
	if err != nil {
		t.Errorf("NewUFSEnv(fakeCli) failed: %s", err)
	}
	got := env.Subnets()
	m := net.CIDRMask(24, 32)
	want := []Subnet{{
		IPNet:    &net.IPNet{IP: net.IPv4(1, 1, 1, 0), Mask: m},
		Backends: []string{"http://1.1.1.1:8001"},
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Subnets() returned unexpected diff (-want +got):\n%s", diff)
	}

	// When UFS side data changed, the cached data will be updated when expired.
	c.svcs = []*ufsmodels.CachingService{{
		Name:          "cachingservice/2.2.2.2",
		Port:          8002,
		ServingSubnet: "2.2.2.2/24",
		State:         ufsmodels.State_STATE_SERVING,
	}}
	// 'got' will not change since not refresh yet.
	got = env.Subnets()
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Subnets() returned unexpected diff (-want +got):\n%s", diff)
	}
	// Set the `expire` to an old time to ensure the cache is expired.
	env.(*ufsEnv).expire = time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	got = env.Subnets()
	want = []Subnet{{
		IPNet:    &net.IPNet{IP: net.IPv4(2, 2, 2, 0), Mask: m},
		Backends: []string{"http://2.2.2.2:8002"},
	}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Subnets() returned unexpected diff (-want +got):\n%s", diff)
	}
}
