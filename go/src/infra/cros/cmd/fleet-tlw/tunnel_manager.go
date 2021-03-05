// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"log"
	"sync"

	"infra/libs/sshtunnel"

	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

// tunnelManager keeps track of SSH tunnels. Any client using tunnelManager must
// call Close() to ensure all tunnels are cleaned up after use.
type tunnelManager struct {
	mu        sync.Mutex
	tunnelMap map[string]*sshtunnel.Tunnel
}

// newTunnelManager creates a new tunnelManager which should be closed after
// use.
func newTunnelManager() *tunnelManager {
	return &tunnelManager{
		tunnelMap: make(map[string]*sshtunnel.Tunnel),
	}
}

// NewTunnel creates a Tunnel and returns it.
func (m *tunnelManager) NewTunnel(localAddr string, remoteAddr string, c *ssh.Client) (*sshtunnel.Tunnel, error) {
	name := "tunnelManager/" + uuid.New().String()
	if _, ok := m.tunnelMap[name]; ok {
		return nil, fmt.Errorf("generated a duplicate UUID, likely due to RNG issue")
	}
	t, err := sshtunnel.NewTunnel(localAddr, remoteAddr, c)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tunnelMap[name] = t
	go m.monitorTunnel(name, t)
	return t, nil
}

func (m *tunnelManager) monitorTunnel(name string, t *sshtunnel.Tunnel) {
	select {
	case err := <-t.MonitorChan:
		log.Printf("received %s; closing tunnel", err)
		t.Close()
		m.mu.Lock()
		defer m.mu.Unlock()
		delete(m.tunnelMap, name)
	case <-t.GetDone():
		// Tunnel closed, so don't do anything.
	}
}

// Close closes all tunnels in the list.
func (m *tunnelManager) Close() {
	var wg sync.WaitGroup
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range m.tunnelMap {
		wg.Add(1)
		go func(t *sshtunnel.Tunnel) {
			defer wg.Done()
			t.Close()
		}(t)
	}
	wg.Wait()
	m.tunnelMap = nil
	log.Printf("sshtunnel manager: All tunnels closed")
}
