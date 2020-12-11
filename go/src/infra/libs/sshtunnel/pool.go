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

// Pool to manage ssh tunnels.
type Pool struct {
	mu   sync.Mutex
	wg   sync.WaitGroup
	pool map[string]*Tunnel
}

// NewPool creates a new pool of ssh tunnels.
func NewPool() *Pool {
	p := &Pool{
		pool: make(map[string]*Tunnel),
	}
	return p
}

// Get creates an sshtunnet and returns it.
func (p *Pool) Get(localAddr string, remoteAddr string, c *ssh.Client) (*Tunnel, string, error) {
	name, err := p.GetUniqueID()
	if err != nil {
		return nil, "", fmt.Errorf("sshtunnel: Error creating a new tunnel: %s", err)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	log.Printf("sshtunnel: Creating tunnel %s.", name)
	t, err := NewTunnel(localAddr, remoteAddr, c)
	if err != nil {
		return nil, "", fmt.Errorf("sshtunnel: Error creating a new tunnel: %s", err)
	}
	p.pool[name] = t
	return t, name, nil
}

// GetUniqueID generates a unique id.
func (p *Pool) GetUniqueID() (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	name := uuid.New().String()
	if _, ok := p.pool[name]; ok {
		return "", fmt.Errorf("sshtunnel: Generated a duplicate uuid")
	}
	return name, nil
}

// Put puts the given tunnel into the pool.
func (p *Pool) Put(name string, t *Tunnel) {
	if t == nil || !t.IsAlive() {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pool[name] = t
}

// Close closes all tunnels in the pool.
func (p *Pool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for name, t := range p.pool {
		p.wg.Add(1)
		go func(n string, t *Tunnel) {
			defer p.wg.Done()
			log.Printf("sshtunnel: Closing tunnel %s.", n)
			t.Close()
			delete(p.pool, n)
		}(name, t)
	}
	p.wg.Wait()
}
