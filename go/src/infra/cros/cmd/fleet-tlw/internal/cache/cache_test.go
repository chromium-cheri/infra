// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

type mockEnv struct {
	healthChecker func(string) bool
}

const mockCfg = `
dev_server = http://1.1.1.1:8082,http://1.1.2.1:8082,http://1.1.3.1:8082,http://1.1.3.2:8082
restricted_subnets = 1.1.1.0/24,1.1.2.0/24,1.1.3.0/24
`

func (e mockEnv) loadConfig() string {
	return mockCfg
}

func (e mockEnv) isBackendHealthy(s string) bool {
	return e.healthChecker(s)
}

func TestAssignBackend(t *testing.T) {
	t.Parallel()
	const dutAddr, filePath = "1.1.3.2", "path/to/file"
	t.Run("dut in a subnet", func(t *testing.T) {
		t.Parallel()
		cm := NewFrontend(mockEnv{func(string) bool { return true }})
		r, err := cm.AssignBackend(dutAddr, filePath)
		if err != nil {
			t.Errorf("could not assign backend: %s", err)
		}
		want := "http://1.1.3."
		if !strings.HasPrefix(r, want) {
			t.Errorf("got %s; not had prefix '%s'", r, want)
		}
		t.Run("backend failover when unhealthy", func(t *testing.T) {
			// Make the backend previously assigned unhealthy. So it won't be
			// assigned anymore.
			cm.env = mockEnv{func(s string) bool { return s != r }}
			r2, err := cm.AssignBackend(dutAddr, filePath)
			if err != nil {
				t.Errorf("could not assign backend: %s", err)
			}
			if r2 == r {
				t.Errorf("did not skip unhealthy backend %s", r)
			}
		})
	})
	t.Run("no backends are healthy", func(t *testing.T) {
		t.Parallel()
		cm := NewFrontend(mockEnv{func(string) bool { return false }})
		if r, err := cm.AssignBackend(dutAddr, filePath); err == nil {
			t.Errorf("assigned to an unhealthy backend %s", r)
		}
	})
	t.Run("load balacing", func(t *testing.T) {
		t.Parallel()
		// Send 101 different request and ensure they are evenly distributed to
		// backends in the subnet.
		cm := NewFrontend(mockEnv{func(string) bool { return true }})
		m := make(map[string]int)
		for i := 0; i < 101; i++ {
			p := fmt.Sprintf("%s-%d", filePath, i)
			r, err := cm.AssignBackend(dutAddr, p)
			if err != nil {
				t.Fail()
			}
			m[r]++
		}
		var c []int
		for _, v := range m {
			c = append(c, v)
		}
		if len(c) != 2 {
			t.Errorf("got %d; want 2 backends", len(c))
		}
		const delta = 5
		if math.Abs(float64(c[0]-c[1])) > delta {
			t.Errorf("the load is not balanced: %d vs %d", c[0], c[1])
		}
	})
	t.Run("dut not in any subnets", func(t *testing.T) {
		t.Parallel()
		cm := NewFrontend(mockEnv{func(string) bool { return true }})
		r, err := cm.AssignBackend("100.1.1.1", "file")
		if err == nil {
			t.Errorf("did not error when assign a DUT out of any subnets; got %s", r)
		}
	})
}
