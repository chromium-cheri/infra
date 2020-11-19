// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package sshtunnel helps create a SSH tunnels between clients.
package sshtunnel

import (
	"fmt"
	"io"
	"net"

	"golang.org/x/crypto/ssh"

	"infra/libs/sshpool"
)

// SSHTunnel to create SSH port forwarding between hosts.
type SSHTunnel struct {
	LocalService    string
	RemoteService   string
	RemoteDevice    string
	sshConfig       *ssh.ClientConfig
	sshClientPool   *sshpool.Pool
	netConnPool     *ConnPool
	netListenerPool *ListenerPool
}

func NewSSHTunnel(config *ssh.ClientConfig) *SSHTunnel {
	t := &SSHTunnel{
		sshConfig:       config,
		sshClientPool:   sshpool.New(config),
		netConnPool:     NewConnPool(),
		netListenerPool: NewListenerPool(),
	}
	return t
}

// GetLocalServiceAddr returns the service address for the service running on
// local system.
func (s *SSHTunnel) GetLocalServiceAddr() string {
	return s.LocalService
}

// GetRemoteDeviceAddr returns the address for the remote host.
func (s *SSHTunnel) GetRemoteDeviceAddr() string {
	return s.RemoteDevice
}

// GetRemoteServiceAddr returns the service address for the service running on
// the remote host.
func (s *SSHTunnel) GetRemoteServiceAddr() string {
	return s.RemoteService
}

// CreateReverseTunnel sets up SSH port forwarding between host and remote
// (RemoteDevice) so that commands sent to the remote service (RemoteService)
// on the remote are forwarded to the local service (LocalService) running on
// the host.
//
// It returns the address and port of the service running on the remote device.
// If anything goes wrong, an error is returned.
func (s *SSHTunnel) CreateReverseTunnel() (string, int32, error) {
	// Connect to the RemoteDevice.
	remoteDeviceConn, err := ssh.Dial("tcp", s.GetRemoteDeviceAddr(), s.sshConfig)
	if err != nil {
		return "", 0, fmt.Errorf("Remote device with SSH address %s is unreachable: %s", s.GetRemoteDeviceAddr(), err)
	}
	s.sshClientPool.Put(s.GetRemoteDeviceAddr(), remoteDeviceConn)
	// Listen on remote server port.
	listener, err := s.netListenerPool.Get(s.GetRemoteServiceAddr(), remoteDeviceConn)
	if err != nil {
		return "", 0, fmt.Errorf("Could not open listener on the remote device due to: %s", err)
	}
	go s.forward(listener)
	tcpAddr := listener.Addr().(*net.TCPAddr)
	return tcpAddr.IP.String(), int32(tcpAddr.Port), nil
}

func (s *SSHTunnel) forward(listener net.Listener) {
	for {
		// Open a connection to LocalService.
		localConn, err := s.netConnPool.Get(s.GetLocalServiceAddr())
		if err != nil {
			panic(fmt.Sprintf("Could not dial into local service due to: %s", err))
		}
		remoteConn, err := listener.Accept()
		s.netConnPool.Put(s.GetRemoteServiceAddr(), remoteConn)
		if err != nil {
			panic(fmt.Sprintf("Remote service unable to accept connection due to: %s", err))
		}

		// Copy localConn.Reader to remoteConn.Writer.
		go func() {
			_, err := io.Copy(localConn, remoteConn)
			if err != nil {
				panic(fmt.Sprintf("io.Copy from local reader to remote write failed due to: %s", err))
			}
		}()
		// Copy remoteConn.Reader to localConn.Writer.
		go func() {
			_, err := io.Copy(remoteConn, localConn)
			if err != nil {
				panic(fmt.Sprintf("io.Copy from remote reader to local writer failed due to: %s", err))
			}
		}()
	}
}

func (s *SSHTunnel) Close() {
	s.sshClientPool.Close()
	s.netConnPool.Close()
	s.netListenerPool.Close()
}
