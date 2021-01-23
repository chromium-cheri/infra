// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"fmt"
	"math"
	"net"
	"strings"
	"testing"
)

type mockEnv struct {
	healthChecker func(string) bool
}

func (e mockEnv) Subnets() ([]Subnet, error) {
	m := net.CIDRMask(24, 32)
	return []Subnet{
		Subnet{
			IPNet:    &net.IPNet{IP: net.IPv4(1, 1, 1, 0), Mask: m},
			Backends: []string{"http://1.1.1.1:8082"},
		},
		Subnet{
			IPNet:    &net.IPNet{IP: net.IPv4(1, 1, 2, 0), Mask: m},
			Backends: []string{"http://1.1.2.1:8082"},
		},
		Subnet{
			IPNet:    &net.IPNet{IP: net.IPv4(1, 1, 3, 0), Mask: m},
			Backends: []string{"http://1.1.3.1:8082", "http://1.1.3.2:8082"},
		},
	}, nil
}

func (e mockEnv) IsBackendHealthy(s string) bool {
	return e.healthChecker(s)
}

func TestAssignBackend(t *testing.T) {
	t.Parallel()
	const dutAddr, filePath = "1.1.3.128", "path/to/file"
	t.Run("dut in a subnet", func(t *testing.T) {
		t.Parallel()
		env := mockEnv{func(string) bool { return true }}
		fe := NewFrontend(env)
		r, err := fe.AssignBackend(dutAddr, filePath)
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
			// Don't add 't.Parallel()' here since it depends on the upper level
			// test result.
			env := mockEnv{func(s string) bool { return s != r }}
			fe := NewFrontend(env)
			r2, err := fe.AssignBackend(dutAddr, filePath)
			if err != nil {
				t.Errorf("AssignBackend(%s) failed: %s", dutAddr, err)
			}
			if r2 == r {
				t.Errorf("AssignBackend(%s) returned unhealthy backend %s", dutAddr, r)
			}
		})
	})
	t.Run("no backends are healthy", func(t *testing.T) {
		t.Parallel()
		env := mockEnv{func(string) bool { return false }}
		fe := NewFrontend(env)
		if r, err := fe.AssignBackend(dutAddr, filePath); err == nil {
			t.Errorf("AssignBackend(%s) succeeded with unhealthy backend %s", dutAddr, r)
		}
	})
	t.Run("load balancing", func(t *testing.T) {
		t.Parallel()
		// Send 101 different request and ensure they are evenly distributed to
		// backends in the subnet.
		env := mockEnv{func(string) bool { return true }}
		fe := NewFrontend(env)
		m := make(map[string]int)
		for i := 0; i < 101; i++ {
			p := fmt.Sprintf("%s-%d", filePath, i)
			r, err := fe.AssignBackend(dutAddr, p)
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
		env := mockEnv{func(string) bool { return true }}
		fe := NewFrontend(env)
		dutAddr := "100.1.1.1"
		r, err := fe.AssignBackend(dutAddr, "file")
		if err == nil {
			t.Errorf("AssignBackend(%s) succeeded with DUT out of any subnet, got %s", dutAddr, r)
		}
	})
}
