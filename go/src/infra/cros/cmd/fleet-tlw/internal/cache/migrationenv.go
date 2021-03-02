// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"fmt"
	"log"
	"strings"

	"infra/cros/cmd/fleet-tlw/internal/ufs"
)

// NewMigrationEnv creates an environment wrapper which including both
// devserverEnv and ufsEnv.
// It is used for the migration from devserverEnv to ufsEnv.
func NewMigrationEnv(ufsService, svcAcct string) (Environment, error) {
	de, err := NewDevserverEnv(AutotestConfig)
	if err != nil {
		return nil, fmt.Errorf("new migration env: %s", err)
	}
	ufscli, err := ufs.NewClient(ufsService, svcAcct)
	if err != nil {
		log.Printf("Fall back to devserverenv due to UFS client failure: %s", err)
		return de, nil
	}
	ue, err := NewUFSEnv(ufscli)
	if err != nil {
		log.Printf("Fall back to devserverenv due to UFS env failure: %s", err)
		return de, nil
	}
	return &migrationEnv{
		devserver: de,
		ufs:       ue,
	}, nil
}

type migrationEnv struct {
	devserver Environment
	ufs       Environment
}

// Subnets returns a merged results from both underlying envs.
func (e migrationEnv) Subnets() []Subnet {
	subnets := e.devserver.Subnets()
	subnets = append(subnets, e.ufs.Subnets()...)
	return subnets
}

func (e migrationEnv) IsBackendHealthy(s string) bool {
	// Check which env backend list the `s` belongs to, and then delegate to
	// that env to check health.
	s = strings.TrimRight(s, "/")
	for _, subnets := range e.devserver.Subnets() {
		for _, b := range subnets.Backends {
			if s == strings.TrimRight(b, "/") {
				return e.devserver.IsBackendHealthy(s)
			}
		}
	}
	return e.ufs.IsBackendHealthy(s)
}

func (e migrationEnv) Close() error {
	var msg []string
	if err := e.devserver.Close(); err != nil {
		msg = append(msg, err.Error())
	}
	if err := e.ufs.Close(); err != nil {
		msg = append(msg, err.Error())
	}
	if len(msg) != 0 {
		return fmt.Errorf("close migration env: %s", strings.Join(msg, ", "))
	}
	return nil
}
