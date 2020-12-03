// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package sshtunnel helps create a SSH tunnels between clients.
package sshtunnel

import (
	"fmt"
	"io"
	"log"
	"net"
	"sync"

	"golang.org/x/crypto/ssh"
)

// Tunnel to create SSH port forwarding between hosts.
type Tunnel struct {
	Client    *ssh.Client
	Listener  net.Listener
	interrupt chan struct{}
	stopped   chan struct{}
	wg        sync.WaitGroup
	wgConn    sync.WaitGroup
	mu        sync.Mutex
}

// NewTunnel sets up SSH port forwarding between host and remote
// (remoteDevice) so that commands sent to the remote address (remoteAddr)
// on the remote are forwarded to the local address (localAddr) running on
// the host.
//
// It returns a new Tunnel that can be closed after use.
func NewTunnel(localAddr string, remoteAddr string, c *ssh.Client) (*Tunnel, error) {
	// Listen on remote server port.
	listener, err := c.Listen("tcp", remoteAddr)
	if err != nil {
		return nil, fmt.Errorf("Could not open listener on the remote device due to: %s", err)
	}
	t := &Tunnel{
		Client:    c,
		Listener:  listener,
		interrupt: make(chan struct{}),
		stopped:   make(chan struct{}),
	}
	log.Printf("sshtunnel: Starting SSH Tunnel.")
	go t.forward(localAddr, remoteAddr)
	return t, nil
}

// RemoteAddr returns the address and port on which the service is
// running on the remote device.
func (t *Tunnel) RemoteAddr() *net.TCPAddr {
	return t.Listener.Addr().(*net.TCPAddr)
}

// Close closes the Tunnel.
func (t *Tunnel) Close() {
	log.Printf("sshtunnel: Tunnel interrupted.")
	close(t.interrupt)
	<-t.stopped
	log.Printf("sshtunnel: Tunnel stopped.")
}

// forward copies the data between the remote and local service for as long as
// the interrupt channel is alive.
func (t *Tunnel) forward(localAddr string, remoteAddr string) {
	for {
		select {
		case <-t.interrupt:
			if err := t.Listener.Close(); err != nil {
				log.Printf("sshtunnel: Error closing remote listener: %s", err)
			}
			t.wg.Wait()
			close(t.stopped)
			return
		default:

			t.wg.Add(1)
			go func() {
				defer t.wg.Done()
				t.mu.Lock()
				defer t.mu.Unlock()
				remoteConn, err := t.Listener.Accept()
				if err != nil {
					if err != io.EOF {
						log.Printf("sshtunnel: Error while accepting connection: %s", err)
					}
				} else {
					t.handleConn(localAddr, remoteConn)
				}
			}()
		}
	}
}

// handleConn is a helper function for forward.
func (t *Tunnel) handleConn(localAddr string, remoteConn net.Conn) {
	t.wg.Add(1)
	go func() {
		defer t.wg.Done()
		localConn, err := net.Dial("tcp", localAddr)
		if err != nil {
			log.Printf("sshtunnel: Error while dialing into local service: %s", err)
		}
		t.copy(remoteConn, localConn)
		t.copy(localConn, remoteConn)
		t.wg.Add(1)
		go func() {
			defer t.wg.Done()
			t.wgConn.Wait()
			if err := localConn.Close(); err != nil {
				log.Printf("sshtunnel: Error while closing net.Conn: %s", err)
			}
			if err := remoteConn.Close(); err != nil {
				log.Printf("sshtunnel: Error while closing net.Conn: %s", err)
			}
		}()
	}()
}

// copy is a helper function performs io.Copy between two net.Conn connections.
func (t *Tunnel) copy(reader net.Conn, writer net.Conn) {
	t.wgConn.Add(1)
	go func() {
		defer t.wgConn.Done()
		_, err := io.Copy(reader, writer)
		if err != nil {
			log.Printf("io.Copy from reader to  writer failed due to: %s", err)
		}
	}()
}
