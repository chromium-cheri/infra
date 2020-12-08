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

	"golang.org/x/crypto/ssh"
)

// Tunnel to create SSH port forwarding between hosts.
type Tunnel struct {
	Client    *ssh.Client
	Listener  net.Listener
	interrupt chan struct{}
	connChan  chan net.Conn
	isOpen    bool
	conns     []net.Conn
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
		connChan:  make(chan net.Conn),
		isOpen:    true,
	}
	log.Printf("sshtunnel: Starting SSH Tunnel.")
	go t.forward(localAddr, remoteAddr)
	return t, nil
}

// RemoteAddr returns the address and port on which the service is
// running on the remote device.
func (t *Tunnel) RemoteAddr() net.Addr {
	return t.Listener.Addr()
}

// Close closes the Tunnel.
func (t *Tunnel) Close() {
	log.Printf("sshtunnel: Tunnel interrupted.")
	t.interrupt <- struct{}{}
	close(t.interrupt)
}

// forward copies the data between the remote and local service for as long as
// the tunnel is not interrupted.
func (t *Tunnel) forward(localAddr string, remoteAddr string) {
	for {
		if !t.isOpen {
			break
		}
		go t.newConn()
		select {
		case <-t.interrupt:
			t.isOpen = false
		case remoteConn := <-t.connChan:
			t.conns = append(t.conns, remoteConn)
			go t.handleConn(localAddr, remoteConn)
		}
	}
	// Close all net.Conns created for this tunnel. We don't care if some
	// haven't finished copying data as the caller is requesting the tunnel to
	// close.
	for _, c := range t.conns {
		err := c.Close()
		if err != nil {
			log.Printf("sshtunnel: Error closing net.Conn: %s", err)
		}
	}
	err := t.Listener.Close()
	if err != nil {
		log.Printf("sshtunnel: Error closing listener: %s", err)
	}
	log.Printf("sshtunnel: Tunnel stopped.")
}

// newConn accepts new connections on the listener.
func (t *Tunnel) newConn() {
	conn, err := t.Listener.Accept()
	if err != nil {
		return
	}
	t.connChan <- conn
}

// handleConn is a helper function for forward.
func (t *Tunnel) handleConn(localAddr string, remoteConn net.Conn) {
	localConn, err := net.Dial("tcp", localAddr)
	if err != nil {
		log.Printf("sshtunnel: Error dialing into local service: %s", err)
	}
	t.conns = append(t.conns, localConn)
	copy := func(reader, writer net.Conn) {
		_, err := io.Copy(reader, writer)
		if err != nil {
			log.Printf("io.Copy from reader to writer failed due to: %s", err)
		}
	}
	go copy(remoteConn, localConn)
	go copy(localConn, remoteConn)
}
