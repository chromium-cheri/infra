// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"sync"

	"golang.org/x/crypto/ssh"
)

// sshClientPool is a pool of SSH clients to reuse.
// Clients are pooled by the hostname they are connected to.
//
// Users should call Get, which returns a client from the pool if available,
// or creates and returns a new client.
// The returned client is not guaranteed to be good,
// e.g., the connection may have broken while the client was in the pool.
// The user should Put the client back into the pool after use.
//
// If the client appears to be bad, the user should not Put the
// client back into the pool.
// The user should Close the bad client to make sure all resources are
// freed.
//
// The user should Close the pool after use, to free any SSH clients
// in the pool.
type client struct {
	*ssh.Client
	knownGood bool
}

func (c *client) close() {
	if c.Client == nil {
		return
	}
	c.Close()
	c.Client = nil
}

type sshClientPool struct {
	mu     sync.Mutex
	pool   map[string][]*client
	config *ssh.ClientConfig
}

func newSSHClientPool(c *ssh.ClientConfig) *sshClientPool {
	return &sshClientPool{
		pool:   make(map[string][]*client),
		config: c,
	}
}

func (p *sshClientPool) Get(host string) (*client, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for n := len(p.pool[host]); n > 0; n-- {
		c := p.pool[host][n-1]
		p.pool[host] = p.pool[host][:n-1]
		if _, err := c.NewSession(); err != nil {
			// This client is probably bad, so close and stop using it.
			go c.close()
			continue
		}
		return c, nil
	}
	c, err := ssh.Dial("tcp", host, p.config)
	return &client{c, false}, err
}

func (p *sshClientPool) Put(host string, c *client) {
	if c == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if c.knownGood {
		p.pool[host] = append(p.pool[host], c)
	} else {
		c.close()
	}
}

func (p *sshClientPool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for hostname, cs := range p.pool {
		for _, c := range cs {
			go c.close()
		}
		delete(p.pool, hostname)
	}
	return nil
}
