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
}

// NewTunnel sets up SSH port forwarding so that commands sent to the remote
// address (remoteAddr) on client "c" are forwarded to the local address
// (localAddr).
//
// It returns a new Tunnel that can be closed after use.
func NewTunnel(localAddr string, remoteAddr string, c *ssh.Client) (*Tunnel, error) {
	// Listen on remote server port.
	listener, err := c.Listen("tcp", remoteAddr)
	if err != nil {
		return nil, fmt.Errorf("Error listening on %s: %s", remoteAddr, err)
	}
	t := &Tunnel{
		Client:    c,
		Listener:  listener,
		interrupt: make(chan struct{}),
	}
	log.Printf("sshtunnel: Starting SSH Tunnel.")
	go t.monitorInterrupt()
	go t.forward(localAddr)
	return t, nil
}

// monitorInterrupt waits on the interrupt channel to close the tunnel.
func (t *Tunnel) monitorInterrupt() {
	<-t.interrupt
	// Interrupts any t.Listener.Accept().
	err := t.Listener.Close()
	if err != nil {
		log.Printf("sshtunnel: Error closing listener: %s", err)
	}
	log.Printf("sshtunnel: Tunnel stopped.")
}

// forward copies the data between the remote and local service for as long as
// the tunnel is not interrupted.
func (t *Tunnel) forward(localAddr string) {
	for {
		conn, err := t.Listener.Accept()
		if err != nil {
			// Since the loop waits on Accept until it receives a connection, it
			// will throw an error if the tunnel is interrupted or closed during
			// this time. This error will be just noise, so don't log it.
			select {
			case <-t.interrupt:
			default:
				log.Printf("Error accepting connection on %s: %s", t.RemoteAddr(), err)
			}
			break
		}
		go func(remoteConn net.Conn) {
			// Channel to monitor the end of use of remoteConn and localConn.
			done := make(chan struct{})
			localConn, err := net.Dial("tcp", localAddr)
			if err != nil {
				log.Printf("sshtunnel: Error dialing into local service: %s", err)
			}
			go t.closeConn(localConn, done)
			go t.closeConn(remoteConn, done)
			go copy(remoteConn, localConn, done)
		}(conn)
	}
}

// copy is a helper function for forward.
func copy(lConn, rConn net.Conn, done chan<- struct{}) {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, err := io.Copy(lConn, rConn)
		if err != nil {
			log.Printf("io.Copy failed due to: %s", err)
		}
	}()
	go func() {
		defer wg.Done()
		_, err := io.Copy(rConn, lConn)
		if err != nil {
			log.Printf("io.Copy failed due to: %s", err)
		}
	}()
	// Wait for both goroutines above to finish and then close the done channel
	// to trigger the close of lConn and rConn.
	wg.Wait()
	close(done)
}

// closeConn closes the provided connection.
func (t *Tunnel) closeConn(conn net.Conn, done <-chan struct{}) {
	select {
	case <-t.interrupt:
		conn.Close()
	case <-done:
		conn.Close()
	}
}

// IsAlive checks if the Tunnel is alive.
func (t *Tunnel) IsAlive() bool {
	// TODO(sanikak): this method probably needs to be a little more robust. But
	// for now, checking if the interrupt channel is open works.
	select {
	case <-t.interrupt:
		return false
	default:
	}
	return true
}

// RemoteAddr returns the address and port on which the service is
// running on the remote device.
func (t *Tunnel) RemoteAddr() net.Addr {
	return t.Listener.Addr()
}

// Close closes the Tunnel.
func (t *Tunnel) Close() {
	log.Printf("sshtunnel: Tunnel interrupted.")
	close(t.interrupt)
}
