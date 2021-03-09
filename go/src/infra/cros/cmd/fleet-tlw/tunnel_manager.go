// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"log"
	"sync"

	"infra/libs/sshtunnel"

	"golang.org/x/crypto/ssh"
)

// tunnelManager keeps track of SSH tunnels. Any client using tunnelManager must
// call Close() to ensure all tunnels are cleaned up after use.
type tunnelManager struct {
	mu      sync.Mutex
	tunnels map[*sshtunnel.Tunnel]bool
}

// newTunnelManager creates a new tunnelManager which should be closed after
// use.
func newTunnelManager() *tunnelManager {
	return &tunnelManager{
		tunnels: make(map[*sshtunnel.Tunnel]bool),
	}
}

// NewTunnel creates a Tunnel and returns it.
func (m *tunnelManager) NewTunnel(localAddr string, remoteAddr string, c *ssh.Client) (*sshtunnel.Tunnel, error) {
	t, err := sshtunnel.NewTunnel(localAddr, remoteAddr, c)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tunnels[t] = true
	go m.monitorTunnel(t)
	return t, nil
}

func (m *tunnelManager) monitorTunnel(t *sshtunnel.Tunnel) {
	// Wait on both MonitorChan and Done channels to avoid closing the tunnel
	// twice in the case where Done returns before MonitorChan closes but after
	// preconditions for MonitorChan have been evaluated.
	select {
	case <-t.MonitorChan:
		// Lock m.tunnels and delete this tunnel reference from m.tunnels.
		m.mu.Lock()
		delete(m.tunnels, t)
		m.mu.Unlock()
		t.Close()
	case <-t.Done():
		// Do nothing because tunnel is closed.
	}

}

// Close closes all tunnels in the list.
func (m *tunnelManager) Close() {
	var wg sync.WaitGroup
	m.mu.Lock()
	defer m.mu.Unlock()
	for t := range m.tunnels {
		wg.Add(1)
		go func(t *sshtunnel.Tunnel) {
			defer wg.Done()
			t.Close()
		}(t)
	}
	wg.Wait()
	m.tunnels = nil
	log.Printf("sshtunnel manager: All tunnels closed")
}
