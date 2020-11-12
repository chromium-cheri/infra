// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package listenerpool helps manage a pool of net.Listeners.
package listenerpool

import (
	"net"
	"sync"

	"golang.org/x/crypto/ssh"
)

// ListenerPool is a pool of net.Conn connections to reuse.
//
// Listeners are pooled by their hostnames.
//
// Users should call Get, which returns a net.Listener from the pool if
// available, or creates and returns a new net.Listener.
// The returned net.Listener is not guaranteed to be good,
//
// The user should put the net.Listener client back into the pool after use.
// The user should not close the net.Listener as Pool will close it if bad.
//
// The user should Close the pool after use, to free any net.Listener in the
// pool.
type ListenerPool struct {
	mu   sync.Mutex
	pool map[string][]net.Listener
}

// New returns a new ListenerPool.
func New() *ListenerPool {
	return &ListenerPool{
		pool: make(map[string][]net.Listener),
	}
}

// Get returns a good net.Listener.
func (p *ListenerPool) Get(host string, conn *ssh.Client) (net.Listener, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for n := len(p.pool[host]) - 1; n >= 0; n-- {
		ln := p.pool[host][n]
		p.pool[host] = p.pool[host][:n]
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		conn.Close()
		return ln, nil
	}
	ln, err := conn.Listen("tcp", host)
	return ln, err
}

// Put puts the listener back in the pool if it is good.
// Otherwise, the listener is closed.
func (p *ListenerPool) Put(host string, ln net.Listener) {
	if ln == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	conn, err := ln.Accept()
	if err != nil {
		return
	}
	conn.Close()
	p.pool[host] = append(p.pool[host], ln)
}

// Close closes all listeners in the Pool.
func (p *ListenerPool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for hostname, lns := range p.pool {
		for _, ln := range lns {
			go ln.Close()
		}
		delete(p.pool, hostname)
	}
	return nil
}
