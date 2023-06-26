// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executor

import "go.chromium.org/chromiumos/config/go/test/api"

func DefaultFilters(req *api.CTPRequest2) ([]*api.Filter, []*api.Filter, error) {
	karbons := []*api.Filter{}
	koffees := []*api.Filter{}

	// Can expand these as needed
	defaultKarbonServices := make(map[string]bool)
	defaultKarbonServices["cros-test-finder"] = true

	// Currently none for default Koffee. I am sure some will come.
	defaultKoffeeServices := make(map[string]bool)

	for _, filter := range req.KarbonFilters {
		_, ok := defaultKarbonServices[filter.Container.ServiceName]
		if ok {
			defaultKarbonServices[filter.Container.ServiceName] = false
		}
	}

	for _, filter := range req.KoffeeFilters {
		_, ok := defaultKoffeeServices[filter.Container.ServiceName]
		if ok {
			defaultKoffeeServices[filter.Container.ServiceName] = false
		}
	}

	for k, v := range defaultKarbonServices {
		if v {
			karbons = append(karbons, resolvedContainer(k, req))
		}
	}

	for k, v := range defaultKoffeeServices {
		if v {
			koffees = append(koffees, resolvedContainer(k, req))
		}
	}
	return karbons, koffees, nil
}

func resolvedContainer(name string, req *api.CTPRequest2) *api.Filter {
	return &api.Filter{
		Container: &api.ContainerInfo{
			ServiceName:   name,
			ContainerPath: req.Build,
		},
	}
}
