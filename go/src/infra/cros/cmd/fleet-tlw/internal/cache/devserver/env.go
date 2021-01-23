// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devserver

import (
	"fmt"
	"io/ioutil"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"infra/cros/cmd/fleet-tlw/internal/cache"
)

// NewEnv creates an instance of Environment.
func NewEnv() cache.Environment {
	return env{cfgReader: func() (string, error) {
		const configFile = "/usr/local/autotest/shadow_config.ini"
		cfg, err := ioutil.ReadFile(configFile)
		if err != nil {
			return "", err
		}
		return string(cfg), nil
	}}
}

type env struct {
	cfgReader func() (string, error)
}

func (e env) Subnets() ([]cache.Subnet, error) {
	cfg, err := e.cfgReader()
	if err != nil {
		return nil, err
	}

	const devserverCfg, subnetCfg = "dev_server = ", "restricted_subnets = "
	var devservers, subnets string
	for _, l := range strings.Split(cfg, "\n") {
		switch {
		case strings.HasPrefix(l, devserverCfg):
			devservers = strings.TrimSpace(strings.TrimPrefix(l, devserverCfg))
		case strings.HasPrefix(l, subnetCfg):
			subnets = strings.TrimSpace(strings.TrimPrefix(l, subnetCfg))
		}
	}
	if len(devservers) == 0 {
		return nil, fmt.Errorf("dev_server config in shadow_config.ini is empty")
	}
	if len(subnets) == 0 {
		return nil, fmt.Errorf("restricted_subnets config in shadow_config.ini is empty")
	}
	// Register all subnets.
	var ss []cache.Subnet
	for _, s := range strings.Split(subnets, ",") {
		_, ipNet, err := net.ParseCIDR(s)
		if err != nil {
			return nil, fmt.Errorf("cannot parse subnet: %s", err)
		}
		ss = append(ss, cache.Subnet{IPNet: ipNet})
	}

	// Group devservers by its subnet.
nextDevserver:
	for _, ds := range strings.Split(devservers, ",") {
		u, err := url.Parse(ds)
		if err != nil {
			return nil, err
		}
		// We actually use 'gs_cache', so replace the devserver port with
		// gs_cache port.
		host, _, _ := net.SplitHostPort(u.Host)
		const gsCachePort = "8888"
		u.Host = net.JoinHostPort(host, gsCachePort)

		ip := net.ParseIP(host)
		for i := range ss {
			if ss[i].IPNet.Contains(ip) {
				ss[i].Backends = append(ss[i].Backends, u.String())
				continue nextDevserver
			}
		}
	}
	for _, s := range ss {
		sort.Strings(s.Backends)
	}
	return ss, nil

}

func (e env) IsBackendHealthy(s string) bool {
	// We think the backend is healthy as long as it responds.
	_, err := http.Get(s)
	return err == nil
}
