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

// TunnelManager to manage SSH tunnels.
type TunnelManager struct {
	mu   sync.Mutex
	wg   sync.WaitGroup
	tMgr []*sshtunnel.Tunnel
}

// NewTunnelManager creates a new Manager of SSH tunnels.
func NewTunnelManager() *TunnelManager {
	m := &TunnelManager{
		tMgr: make([]*sshtunnel.Tunnel, 0),
	}
	return m
}

// Get creates a Tunnel and returns it.
func (m *TunnelManager) Get(localAddr string, remoteAddr string, c *ssh.Client) (*sshtunnel.Tunnel, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, err := sshtunnel.NewTunnel(localAddr, remoteAddr, c)
	if err != nil {
		return nil, err
	}
	m.tMgr = append(m.tMgr, t)
	return t, nil
}

// Put puts the given tunnel into the pool.
func (m *TunnelManager) Put(name string, t *sshtunnel.Tunnel) {
	if t == nil || !t.IsAlive() {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tMgr = append(m.tMgr, t)
}

// Close closes all tunnels in the list.
func (m *TunnelManager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, t := range m.tMgr {
		m.wg.Add(1)
		go func(i int, t *sshtunnel.Tunnel) {
			defer m.wg.Done()
			t.Close()
		}(i, t)
	}
	m.wg.Wait()
	// Reset the tunnel list.
	m.tMgr = make([]*sshtunnel.Tunnel, 0)
	log.Printf("sshtunnel manager: All tunnels closed")
}
