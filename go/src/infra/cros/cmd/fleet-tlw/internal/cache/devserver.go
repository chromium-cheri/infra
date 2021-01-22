// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"fmt"
	"net"
	"net/url"
	"sort"
	"strings"
)

func loadDevserverCfg(cfg string) ([]subnet, error) {
	// Before the UFS is ready, we read `shadow_config.ini` to load devservers
	// and restricted subnets.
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
	var ss []subnet
	for _, s := range strings.Split(subnets, ",") {
		_, ipNet, err := net.ParseCIDR(s)
		if err != nil {
			return nil, fmt.Errorf("loadDevserverCfg: parsing subnet: %s", err)
		}
		ss = append(ss, subnet{ipNet: ipNet})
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
			if ss[i].ipNet.Contains(ip) {
				ss[i].backends = append(ss[i].backends, u.String())
				continue nextDevserver
			}
		}
	}
	for _, s := range ss {
		sort.Strings(s.backends)
	}
	return ss, nil
}
