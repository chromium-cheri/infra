// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"fmt"
	"hash/fnv"
	"io/ioutil"
	"net"

	"infra/cros/cmd/fleet-tlw/internal/netwrapper"
)

// Environment is the runtime dependencies, e.g. networking, etc. of the
// implementation.
type Environment interface {
	loadConfig() string
	dnsLookup(string) (string, error)
	// TODO(guocb) Remove health checker below after migration to caching
	// cluster. Health checking for devservers are necessary since they are not
	// highly available.
	isServerHealthy(string) bool
}

// NewEnv creates an instance of Environment.
func NewEnv() Environment {
	return defaultEnv{}
}

type backendsOfSubnet struct {
	subnet   *net.IPNet
	backends []string
}

// Manager manages caching backends and resolves client requests to one of them.
type Manager struct {
	env      Environment
	backends []*backendsOfSubnet
}

// NewManager creates a new cache manager.
func NewManager(env Environment) *Manager {
	// TODO (guocb) Fetch caching backends data from UFS after migration to
	// caching cluster.
	s, err := fetchDevservers(env.loadConfig())
	if err != nil {
		panic(fmt.Sprintf("cache: NewManager: %s", err))
	}
	return &Manager{env: env, backends: s}
}

// Resolve resolves input DUT and file to a caching backend (host:port) ready
// for use.
func (m *Manager) Resolve(dutName, filePath string) (string, error) {
	sip, err := m.env.dnsLookup(dutName)
	if err != nil {
		return "", err
	}

	// Get cache backends serving the DUT subnet.
	var backends []string
	ip := net.ParseIP(sip)
	for _, ss := range m.backends {
		if ss.subnet.Contains(ip) {
			backends = ss.backends
			break
		}
	}
	if len(backends) == 0 {
		return "", fmt.Errorf("no cache backends serving %s(%s) %v", dutName, sip, m.backends)
	}
	// Get a cache backend according to the hash value of 'filePath'.
	c, err := m.selectServer(filePath, backends)
	if err != nil {
		return "", fmt.Errorf("select server for %s(%s): %s", dutName, sip, err)
	}
	return c, nil
}

// selectServer select one server from a list based on 'mod N' algorithm.
func (m *Manager) selectServer(fileName string, backends []string) (string, error) {
	l := len(backends)
	h := hash(fileName)
	// Ensure it is healthy before return.
	for offset := 0; offset < l; offset++ {
		s := backends[(h+offset)%l]
		if m.env.isServerHealthy(s) {
			return s, nil
		}
	}
	return "", fmt.Errorf("None of %v is healthy", backends)
}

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

func (e defaultEnv) dnsLookup(hostname string) (string, error) {
	return netwrapper.LookupHost(hostname)
}
func (e defaultEnv) isServerHealthy(s string) bool {
	return isDevserverHealthy(s)
}
