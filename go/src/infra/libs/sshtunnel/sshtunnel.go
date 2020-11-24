// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package sshtunnel helps create a SSH tunnels between clients.
package sshtunnel

import (
	"fmt"
	"io"
	"net"
	"sync"

	"golang.org/x/crypto/ssh"

	"infra/libs/sshpool"
)

// SSHTunnel to create SSH port forwarding between hosts.
type SSHTunnel struct {
	sshConfig       *ssh.ClientConfig
	sshClientPool   *sshpool.Pool
	netConnPool     *ConnPool
	netListenerPool *ListenerPool
	interrupt       chan struct{}
	stopped         chan struct{}
	wg              sync.WaitGroup
}

// NewSSHTunnel returns a new *SSHTunnel.
func NewSSHTunnel(config *ssh.ClientConfig) *SSHTunnel {
	t := &SSHTunnel{
		sshConfig:       config,
		sshClientPool:   sshpool.New(config),
		netConnPool:     NewConnPool(),
		netListenerPool: NewListenerPool(),
		interrupt:       make(chan struct{}),
		stopped:         make(chan struct{}),
	}
	return t
}

// CreateReverseTunnel sets up SSH port forwarding between host and remote
// (remoteDevice) so that commands sent to the remote service (remoteService)
// on the remote are forwarded to the local service (localService) running on
// the host.
//
// It returns the address and port of the service running on the remote device.
// If anything goes wrong, an error is returned.
func (s *SSHTunnel) CreateReverseTunnel(localService string, remoteService string, remoteDevice string) (string, int32, error) {
	// Connect to the RemoteDevice.
	remoteDeviceConn, err := ssh.Dial("tcp", remoteDevice, s.sshConfig)
	if err != nil {
		return "", 0, fmt.Errorf("Remote device with SSH address %s is unreachable: %s", remoteDevice, err)
	}
	s.sshClientPool.Put(remoteDevice, remoteDeviceConn)
	// Listen on remote server port.
	listener, err := s.netListenerPool.Get(remoteService, remoteDeviceConn)
	if err != nil {
		return "", 0, fmt.Errorf("Could not open listener on the remote device due to: %s", err)
	}
	go func() {
		s.wg.Add(1)
		defer s.wg.Done()
		s.forward(localService, remoteService, listener)
	}()

	tcpAddr := listener.Addr().(*net.TCPAddr)
	return tcpAddr.IP.String(), int32(tcpAddr.Port), nil
}

// forward copies the data between the remote and local service for as long as
// the interrupt channel is alive.
func (s *SSHTunnel) forward(localService string, remoteService string, listener net.Listener) {
	defer close(s.stopped)
	for {
		select {
		case <-s.interrupt:
			break
		default:
			// Open a connection to LocalService.
			localConn, err := s.netConnPool.Get(localService)
			if err != nil {
				panic(fmt.Sprintf("Could not dial into local service due to: %s", err))
			}
			remoteConn, err := listener.Accept()
			if err != nil {
				panic(fmt.Sprintf("Remote service unable to accept connection due to: %s", err))
			}
			s.netConnPool.Put(remoteService, remoteConn)
			// Copy remoteConn.Reader to localConn.Writer.
			go func() {
				s.wg.Add(1)
				defer s.wg.Done()
				_, err := io.Copy(remoteConn, localConn)
				if err != nil {
					panic(fmt.Sprintf("io.Copy from remote reader to local writer failed due to: %s", err))
				}
			}()
			// Copy localConn.Reader to remoteConn.Writer.
			go func() {
				s.wg.Add(1)
				defer s.wg.Done()
				_, err := io.Copy(localConn, remoteConn)
				if err != nil {
					panic(fmt.Sprintf("io.Copy from local reader to remote write failed due to: %s", err))
				}
			}()
		}
	}
}

// Close closes the SSHTunnel. It closes the channel interrupt to gracefully
// interrupt the forward method execution, then waits for all goroutines to
// finish, and then closes all pools created for the tunnel.
func (s *SSHTunnel) Close() {
	close(s.interrupt)
	<-s.stopped
	s.wg.Wait()
	s.sshClientPool.Close()
	s.netConnPool.Close()
	s.netListenerPool.Close()
}
