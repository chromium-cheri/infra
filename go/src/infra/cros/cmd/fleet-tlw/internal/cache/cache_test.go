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
	const dutAddr, filePath = "1.1.3.2", "path/to/file"
	t.Run("dut in a subnet", func(t *testing.T) {
		env = mockEnv{func(string) bool { return true }}
		cm := NewFrontend()
		r, err := cm.AssignBackend(dutAddr, filePath)
		if err != nil {
			t.Errorf("AssignBackend(%s) failed: %s", dutAddr, err)
		}
		want := "http://1.1.3."
		if !strings.HasPrefix(r, want) {
			t.Errorf("AssignBackend(%s) = %s, not start with '%s'", dutAddr, r, want)
		}
		t.Run("backend failover when unhealthy", func(t *testing.T) {
			// Make the backend previously assigned unhealthy. So it won't be
			// assigned anymore.
			env = mockEnv{func(s string) bool { return s != r }}
			r2, err := cm.AssignBackend(dutAddr, filePath)
			if err != nil {
				t.Errorf("AssignBackend(%s) failed: %s", dutAddr, err)
			}
			if r2 == r {
				t.Errorf("AssignBackend(%s) returned unhealthy backend %s", dutAddr, r)
			}
		})
	})
	t.Run("no backends are healthy", func(t *testing.T) {
		env = mockEnv{func(string) bool { return false }}
		cm := NewFrontend()
		if r, err := cm.AssignBackend(dutAddr, filePath); err == nil {
			t.Errorf("AssignBackend(%s) succeeded with unhealthy backend %s", dutAddr, r)
		}
	})
	t.Run("load balancing", func(t *testing.T) {
		// Send 101 different request and ensure they are evenly distributed to
		// backends in the subnet.
		env = mockEnv{func(string) bool { return true }}
		cm := NewFrontend()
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
			t.Errorf("AssignBackend() failed to distribute to two backends; got %d", len(c))
		}
		const delta = 5
		if math.Abs(float64(c[0]-c[1])) > delta {
			t.Errorf("AssignBackend() failed to distribute workload evenly; got %d vs %d", c[0], c[1])
		}
	})
	t.Run("dut not in any subnets", func(t *testing.T) {
		env = mockEnv{func(string) bool { return true }}
		cm := NewFrontend()
		dutAddr := "100.1.1.1"
		r, err := cm.AssignBackend(dutAddr, "file")
		if err == nil {
			t.Errorf("AssignBackend(%s) succeeded with DUT out of any subnet, got %s", dutAddr, r)
		}
	})
}
