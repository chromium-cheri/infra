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
	netConnPool        *ConnPool
	remoteDeviceClient *ssh.Client
	remoteListener     net.Listener
	interrupt          chan string
	lnAccepted         chan net.Conn
	wg                 sync.WaitGroup
}

// CreateReverseTunnel sets up SSH port forwarding between host and remote
// (remoteDevice) so that commands sent to the remote service (remoteService)
// on the remote are forwarded to the local service (localService) running on
// the host.
//
// It returns a new Tunnel that can be closed after use.
func CreateReverseTunnel(localService string, remoteService string, remoteDeviceClient *ssh.Client) (*Tunnel, error) {
	connPool := NewConnPool()
	// Listen on remote server port.
	listener, err := remoteDeviceClient.Listen("tcp", remoteService)
	s := &Tunnel{
		netConnPool:        connPool,
		remoteDeviceClient: remoteDeviceClient,
		remoteListener:     listener,
		interrupt:          make(chan string),
		lnAccepted:         make(chan net.Conn),
	}
	if err != nil {
		return nil, fmt.Errorf("Could not open listener on the remote device due to: %s", err)
	}
	func() {
		s.wg.Add(1)
		log.Printf("sshtunnel: Starting SSH Tunnel.")
		go s.forward(localService, remoteService)
	}()
	return s, nil
}

// GetRemoteListenerAddr returns the address and port on which the service is
// running on the remote device.
func (s *Tunnel) GetRemoteListenerAddr() (string, int32) {
	tcpAddr := s.remoteListener.Addr().(*net.TCPAddr)
	return tcpAddr.IP.String(), int32(tcpAddr.Port)
}

// Close closes the Tunnel. It sends a message through the interrupt channel
// to gracefully stop the forward method execution, then closes the interrupt
// channel, waits for all goroutines to finish, and then closes ConnPool and
// ssh.Client created for the tunnel.
func (s *Tunnel) Close() {
	s.interrupt <- "close"
	close(s.interrupt)
	s.wg.Wait()
	if err := s.remoteListener.Close(); err != nil {
		log.Fatalf("sshtunnel: There was a problem closing the listener on the remote device: %s", err)
	}
	if err := s.netConnPool.Close(); err != nil {
		log.Fatalf("sshtunnel: There was a problem closing some net.Conn connections: %s", err)
	}
	err := s.remoteDeviceClient.Close()
	if err != nil {
		log.Fatalf("sshtunnel: There was a problem closing the ssh connection to %s: %s", s.remoteDeviceClient.RemoteAddr(), err)
	}
	log.Printf("sshtunnel: Tunnel closed.")
}

// forward copies the data between the remote and local service for as long as
// the interrupt channel is alive.
func (s *Tunnel) forward(localService string, remoteService string) {
	defer s.wg.Done()
	// Open a connection to LocalService.
	localConn, err := s.netConnPool.Get(localService)
	if err != nil {
		log.Fatalf("sshtunnel: Could not dial into local service due to: %s", err)
	}
	for {
		if !s.isInterrupted() {
			s.wg.Add(1)
			go func() {
				defer s.wg.Done()
				remoteConn, err := s.remoteListener.Accept()
				if err != nil {
					log.Fatalf("sshtunnel: Remote service unable to accept connection due to: %s", err)
					close(s.lnAccepted)
				} else {
					s.lnAccepted <- remoteConn
				}
			}()
			select {
			case conn := <-s.lnAccepted:
				s.netConnPool.Put(remoteService, conn)
				// Copy remoteConn.Reader to localConn.Writer.
				s.copy(conn, localConn)
				// Copy localConn.Reader to remoteConn.Writer.
				s.copy(localConn, conn)
			default:
			}
		} else {
			log.Printf("sshtunnel: Listener has been interrupted.")
			break
		}
	}
}

// isInterrupted returns whether the channel has been interrupted or not.
func (s *Tunnel) isInterrupted() bool {
	select {
	case <-s.interrupt:
		return true
	default:
	}
	return false
}

// copy is a helper function performs io.Copy between two net.Conn connections.
func (s *Tunnel) copy(reader net.Conn, writer net.Conn) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		_, err := io.Copy(reader, writer)
		if err != nil {
			log.Fatalf("io.Copy from reader to  writer failed due to: %s", err)
		}
	}()
}
