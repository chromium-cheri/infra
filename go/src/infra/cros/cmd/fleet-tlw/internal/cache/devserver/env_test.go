// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devserver

import (
	"net"
	"testing"

	"github.com/google/go-cmp/cmp"

	"infra/cros/cmd/fleet-tlw/internal/cache"
)

const mockCfg = `
dev_server = http://1.1.1.1:8082,http://1.1.2.1:8082,http://1.1.3.2:8082,http://1.1.3.1:8082
restricted_subnets = 1.1.1.0/24,1.1.2.0/24,1.1.3.0/24
`

func TestSubnets(t *testing.T) {
	t.Parallel()
	e := env{cfgReader: func() (string, error) {
		return mockCfg, nil
	}}

	got, err := e.Subnets()
	if err != nil {
		t.Errorf("Subnets() failed: %s", err)
	}
	if l := len(got); l != 3 {
		t.Errorf("Subnets() got %d subnets, want 3", l)
	}

	m := net.CIDRMask(24, 32)
	want := []cache.Subnet{
		cache.Subnet{
			IPNet:    &net.IPNet{IP: net.IPv4(1, 1, 1, 0), Mask: m},
			Backends: []string{"http://1.1.1.1:8888"},
		},
		cache.Subnet{
			IPNet:    &net.IPNet{IP: net.IPv4(1, 1, 2, 0), Mask: m},
			Backends: []string{"http://1.1.2.1:8888"},
		},
		cache.Subnet{
			IPNet:    &net.IPNet{IP: net.IPv4(1, 1, 3, 0), Mask: m},
			Backends: []string{"http://1.1.3.1:8888", "http://1.1.3.2:8888"},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Subnets() returned unexpected diff (-want +got):\n%s", diff)
	}
}
