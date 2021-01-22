// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"fmt"
	"hash/fnv"
	"io/ioutil"
	"log"
	"net"
	"net/http"
)

// Environment is the runtime dependencies, e.g. networking, etc. of the
// implementation. The main goal of this interface is for unit test.
type Environment interface {
	loadConfig() string
	// TODO(guocb) Remove health checker below after migration to caching
	// cluster. Health checking for devservers are necessary since they are not
	// highly available.
	isBackendHealthy(string) bool
}

// NewEnv creates an instance of Environment.
func NewEnv() Environment {
	return defaultEnv{}
}

type subnet struct {
	ipNet    *net.IPNet
	backends []string
}

// Frontend manages caching backends and resolves client requests to one of them.
type Frontend struct {
	env      Environment
	backends []subnet
}

// NewFrontend creates a new cache manager.
func NewFrontend(env Environment) *Frontend {
	// TODO (guocb) Fetch caching backends data from UFS after migration to
	// caching cluster.
	s, err := loadDevserverCfg(env.loadConfig())
	if err != nil {
		log.Fatalln(err.Error())
	}
	return &Frontend{env: env, backends: s}
}

// AssignBackend assigns a healthy backend for the request on `filePath` from
// `dutAddr`.
func (m *Frontend) AssignBackend(dutAddr, filePath string) (string, error) {
	// Get cache backends serving the DUT subnet.
	backends := m.filterBySubnet(net.ParseIP(dutAddr))
	if len(backends) == 0 {
		return "", fmt.Errorf("no cache backends serving %s. All backends are %v", dutAddr, m.backends)
	}
	// Get a cache backend according to the hash value of 'filePath'.
	c, err := m.selectBackend(filePath, backends)
	if err != nil {
		return "", fmt.Errorf("select back end for %s: %s", dutAddr, err)
	}
	return c, nil
}

func (m *Frontend) filterBySubnet(ip net.IP) []string {
	for _, ss := range m.backends {
		if ss.ipNet.Contains(ip) {
			return ss.backends
		}
	}
	return nil
}

// selectBackend select one Backend from a list based on 'mod N' algorithm.
func (m *Frontend) selectBackend(fileName string, backends []string) (string, error) {
	l := len(backends)
	h := hash(fileName)
	// Ensure it is healthy before return.
	for offset := 0; offset < l; offset++ {
		s := backends[(h+offset)%l]
		if m.env.isBackendHealthy(s) {
			return s, nil
		}
	}
	return "", fmt.Errorf("None of %v is healthy", backends)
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

type defaultEnv struct{}

func (e defaultEnv) loadConfig() string {
	const configFile = "/usr/local/autotest/shadow_config.ini"
	cfg, err := ioutil.ReadFile(configFile)
	if err != nil {
		panic(err)
	}
	return string(cfg)
}

func (e defaultEnv) isBackendHealthy(s string) bool {
	// We think the backend is healthy as long as it responds.
	_, err := http.Get(s)
	return err == nil
}
