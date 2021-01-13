// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"fmt"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

type mockEnv struct{}

const mockCfg = `
dev_server = http://1.1.1.1:8082,http://1.1.2.1:8082,http://1.1.3.1:8082,http://1.1.3.2:8082
restricted_subnets = 1.1.1.0/24,1.1.2.0/24,1.1.3.0/24
`

func (e mockEnv) loadConfig() string {
	return mockCfg
}
func (e mockEnv) dnsLookup(name string) (string, error) {
	return strings.Split(name, "-")[1], nil
}

var healthyChecker func(string) bool

func (e mockEnv) isServerHealthy(s string) bool {
	return healthyChecker(s)
}

func TestResolve(t *testing.T) {
	t.Parallel()
	Convey("Resolve a request to a backend:", t, func() {
		const dutName, filePath = "dut-1.1.3.2", "path/to/file"
		cm := NewManager(mockEnv{})
		So(cm, ShouldNotBeNil)
		Convey("Dut in a subnet:", func() {
			healthyChecker = func(string) bool { return true }
			r, err := cm.Resolve(dutName, filePath)
			So(err, ShouldBeNil)
			So(r, ShouldStartWith, "http://1.1.3.")

			Convey("Test chelth checking:", func() {
				Convey("Skip a server when it is unhealthy:", func() {
					healthyChecker = func(s string) bool { return s != r }
					r2, err := cm.Resolve(dutName, filePath)
					So(err, ShouldBeNil)
					So(r2, ShouldNotEqual, r)

				})
				Convey("No servers are healthy:", func() {
					healthyChecker = func(string) bool { return false }
					_, err := cm.Resolve(dutName, filePath)
					So(err, ShouldNotBeNil)
				})
			})
			Convey("Test load balancing:", func() {
				// Send 101 request and ensure they are evenly distributed to
				// backends in the subnet.
				m := make(map[string]int)
				for i := 0; i < 101; i++ {
					p := fmt.Sprintf("%s-%d", filePath, i)
					r, err := cm.Resolve(dutName, p)
					So(err, ShouldBeNil)
					m[r]++
				}
				// There are two backends in the subnet.
				So(len(m), ShouldEqual, 2)
				var c []int
				for _, v := range m {
					c = append(c, v)
				}
				So(c[0], ShouldAlmostEqual, c[1], 5)
			})
		})
		Convey("Dut not in any subnets:", func() {
			_, err := cm.Resolve("dut-100.1.1.1", "file")
			So(err, ShouldNotBeNil)
		})
	})
}
