// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package listenerpool helps manage a pool of SSH clients.
package listenerpool

import (
	"net"
	"sync"

	"golang.org/x/crypto/ssh"
)

// ListenerPool is a pool of net.Listener clients to reuse.
type ListenerPool struct {
	mu           sync.Mutex
	listenerPool map[string][]*net.Listener
}

// New returns a new ListenerPool.
func New() *ListenerPool {
	return &ListenerPool{
		listenerPool: make(map[string][]*net.Listener),
	}
}

// Get returns a good Listener.
func (p *ListenerPool) Get(host string) (net.Conn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for n := len(p.listenerPool[host]) - 1; n >= 0; n-- {
		// c := p.listenerPool[host][n]
		p.listenerPool[host] = p.listenerPool[host][:n]
		ln, err := net.Dial("tcp", host)
		if err != nil {
			go ln.Close()
			continue
		}
	}
	ln, err := net.Dial("tcp", host)
	return ln, err
}

// Get returns a good Listener.
func (p *ListenerPool) Start(host string, conn *ssh.Client) (net.Listener, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for n := len(p.listenerPool[host]) - 1; n >= 0; n-- {
		// c := p.listenerPool[host][n]
		p.listenerPool[host] = p.listenerPool[host][:n]
		ln, err := conn.Listen("tcp", host)
		if err != nil {
			go ln.Close()
			continue
		}
	}
	ln, err := conn.Listen("tcp", host)
	return ln, err
}

// // Close closes all Listeners in the Pool.
// func (p *ListenerPool) Close() error {
// 	p.mu.Lock()
// 	defer p.mu.Unlock()
// 	for hostname, cs := range p.listenerPool {
// 		for _, ln := range cs {
// 			go ln.Close()
// 		}
// 		delete(p.listenerPool, hostname)
// 	}
// 	return nil
// }
