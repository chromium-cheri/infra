// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sshtunnel

import (
	"fmt"
	"log"
	"sync"

	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"
)

// Manager to manage SSH tunnels.
type Manager struct {
	mu   sync.Mutex
	wg   sync.WaitGroup
	tMgr map[string]*Tunnel
}

// NewManager creates a new Manager of SSH tunnels.
func NewManager() *Manager {
	m := &Manager{
		tMgr: make(map[string]*Tunnel),
	}
	return m
}

// Get creates a Tunnel and returns it.
func (m *Manager) Get(localAddr string, remoteAddr string, c *ssh.Client) (*Tunnel, string, error) {
	name, err := m.GetUniqueID()
	if err != nil {
		return nil, "", fmt.Errorf("sshtunnel: Error creating a new tunnel: %s", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logf("Creating tunnel %s", name)
	t, err := NewTunnel(localAddr, remoteAddr, c)
	if err != nil {
		return nil, "", fmt.Errorf("sshtunnel manager: Error creating a new tunnel: %s", err)
	}
	m.tMgr[name] = t
	return t, name, nil
}

// GetUniqueID generates a unique id.
func (m *Manager) GetUniqueID() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	name := uuid.New().String()
	if _, ok := m.tMgr[name]; ok {
		return "", fmt.Errorf("sshtunnel manager: Generated a duplicate uuid")
	}
	return name, nil
}

// Put puts the given tunnel into the pool.
func (m *Manager) Put(name string, t *Tunnel) {
	if t == nil || !t.IsAlive() {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tMgr[name] = t
}

// Close closes all tunnels in the pool.
func (m *Manager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for name, t := range m.tMgr {
		m.wg.Add(1)
		go func(n string, t *Tunnel) {
			defer m.wg.Done()
			m.logf("Closing tunnel %s", n)
			t.Close()
			delete(m.tMgr, n)
		}(name, t)
	}
	m.wg.Wait()
}

func (m *Manager) logf(msg string, args ...interface{}) {
	log.Printf("sshtunnel manager: %s", fmt.Sprintf(msg, args...))
}
