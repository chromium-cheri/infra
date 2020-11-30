// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package sshtunnel

import (
	"log"
	"net"
	"sync"
)

// ConnPool is a pool of net.Conn connections to reuse.
//
// Connections are pooled by their hostnames.
//
// Users should call Get, which returns a net.Conn from the pool if available,
// or creates and returns a new net.Conn.
// The returned net.Conn is not guaranteed to be good,
//
// The user should put the net.Conn client back into the pool after use.
// The user should not close the net.Conn as Pool will close it if bad.
//
// The user should Close the pool after use, to free any net.Conn in the pool.
type ConnPool struct {
	mu   sync.Mutex
	pool map[string][]net.Conn
	wg   sync.WaitGroup
}

// NewConnPool returns a new ConnPool.
func NewConnPool() *ConnPool {
	return &ConnPool{
		pool: make(map[string][]net.Conn),
	}
}

// Get returns a good connection.
func (p *ConnPool) Get(host string) (net.Conn, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	// Each host in the map can have a list of net.Conn connections. Go through
	// this list and return a "good" connection.
	for n := len(p.pool[host]) - 1; n >= 0; n-- {
		c := p.pool[host][n]
		p.pool[host] = p.pool[host][:n]
		_, err := c.Read(make([]byte, 1))
		if err != nil {
			go p.closeConn(c)
			continue
		}
		return c, nil
	}
	c, err := net.Dial("tcp", host)
	return c, err
}

// Put puts the connection back in the pool if it is good.
// Otherwise, the connection is closed.
func (p *ConnPool) Put(host string, c net.Conn) {
	if c == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	_, err := c.Read(make([]byte, 1))
	if err != nil {
		go p.closeConn(c)
		return
	}
	p.pool[host] = append(p.pool[host], c)
}

// Close closes all connections in the Pool.
func (p *ConnPool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	for hostname, cs := range p.pool {
		for _, c := range cs {
			go p.closeConn(c)
		}
		delete(p.pool, hostname)
	}
	p.wg.Wait()
	return nil
}

// closeConn closes the supplied net.Conn.
func (p *ConnPool) closeConn(conn net.Conn) {
	p.wg.Add(1)
	defer p.wg.Done()
	if err := conn.Close(); err != nil {
		log.Printf("sshtunnel: Error occurred while closing net.Conn: %s", err)
	}
}
