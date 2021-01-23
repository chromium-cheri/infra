// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"fmt"
	"hash/fnv"
	"log"
	"net"
)

// Environment is the runtime dependencies, e.g. networking, etc. of the
// implementation. The main goal of it is for unit test.
type Environment interface {
	Subnets() ([]Subnet, error)
	// TODO(guocb) Remove health checker below after migration to caching
	// cluster. Health checking for devservers are necessary since they are not
	// highly available.
	IsBackendHealthy(string) bool
}

// Subnet is a network in labs (i.e. test VLAN).
// DUTs can only access caching backends in the same Subnet.
type Subnet struct {
	IPNet    *net.IPNet
	Backends []string
}

// Frontend manages caching backends and assigns backends for client requests.
type Frontend struct {
	env     Environment
	subnets []Subnet
}

// NewFrontend creates a new cache frontend.
func NewFrontend(env Environment) *Frontend {
	s, err := env.Subnets()
	if err != nil {
		log.Fatalln(err.Error())
	}
	return &Frontend{env: env, subnets: s}
}

// AssignBackend assigns a healthy backend to the request from `dutAddr` on
// `filePath`.
func (f *Frontend) AssignBackend(dutAddr, filePath string) (string, error) {
	// Get cache backends serving the DUT subnet.
	subnet := f.findSubnet(net.ParseIP(dutAddr))
	if subnet == nil {
		return "", fmt.Errorf("%q is not in any cache subnets (all subnets: %v)", dutAddr, f.subnets)
	}
	// Get a cache backend according to the hash value of 'filePath'.
	c, err := subnet.findBackend(filePath, f.env.IsBackendHealthy)
	if err != nil {
		return "", fmt.Errorf("select backend for %q: %s", dutAddr, err)
	}
	return c, nil
}

func (f *Frontend) findSubnet(ip net.IP) *Subnet {
	for i := range f.subnets {
		if f.subnets[i].IPNet.Contains(ip) {
			return &f.subnets[i]
		}
	}
	return nil
}

// findBackend finds one healthy backend from the current subnet according to
// the requested `fileName` using 'mod N' algorithm.
func (s *Subnet) findBackend(fileName string, healthChecker func(string) bool) (string, error) {
	l := len(s.Backends)
	h := hash(fileName)
	// Ensure it is healthy before return.
	for offset := 0; offset < l; offset++ {
		s := s.Backends[(h+offset)%l]
		if healthChecker(s) {
			return s, nil
		}
	}
	return "", fmt.Errorf("None of %v is healthy", s.Backends)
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
