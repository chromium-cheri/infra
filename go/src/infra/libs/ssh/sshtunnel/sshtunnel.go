// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package sshtunnel helps create a SSH tunnels between clients.
package sshtunnel

import (
	"fmt"
	"io"
	"net"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/libs/net/connpool"
	"infra/libs/net/listenerpool"
	"infra/libs/ssh/sshpool"
)

// ConnEndpoint stores address (in "hostname:port" format) of any host.
type ConnEndpoint struct {
	Addr string
}

// GetAddr returns host address in the format "hostname:port".
func (c *ConnEndpoint) GetAddr() string {
	return c.Addr
}

// SSHTunnel to create SSH port forwarding between hosts.
type SSHTunnel struct {
	LocalService    *ConnEndpoint
	RemoteService   *ConnEndpoint
	RemoteDevice    *ConnEndpoint
	SSHClientPool   *sshpool.SSHPool
	NetConnPool     *connpool.ConnPool
	NetListenerPool *listenerpool.ListenerPool
}

// GetLocalServiceAddr returns the service address for the service running on
// local system.
func (s *SSHTunnel) GetLocalServiceAddr() string {
	return s.LocalService.GetAddr()
}

// GetRemoteDeviceAddr returns the address for the remote host.
func (s *SSHTunnel) GetRemoteDeviceAddr() string {
	return s.RemoteDevice.GetAddr()
}

// GetRemoteServiceAddr returns the service address for the service running on
// the remote host.
func (s *SSHTunnel) GetRemoteServiceAddr() string {
	return s.RemoteService.GetAddr()
}

// CreateReverseTunnel sets up SSH port forwarding between host and remote
// (remoteDevice) so that commands sent to the remote service (remoteService)
// on the remote are forwarded to the local service (localService) running on
// the host.
//
// It returns the address and port of the service running on the remote device.
// If anything goes wrong, an error is returned.
func (s *SSHTunnel) CreateReverseTunnel() (string, int32, error) {
	// Connect to the RemoteDevice.
	remoteDeviceConn, err := s.SSHClientPool.Get(s.GetRemoteDeviceAddr())
	if err != nil {
		return "", 0, status.Errorf(codes.FailedPrecondition, "Remote device with SSH address %s is unreachable: %s", s.GetRemoteDeviceAddr(), err)
	}
	s.SSHClientPool.Put(s.GetRemoteDeviceAddr(), remoteDeviceConn)
	// Listen on remote server port.
	listener, err := s.NetListenerPool.Get(s.GetRemoteServiceAddr(), remoteDeviceConn)
	if err != nil {
		return "", 0, status.Errorf(codes.FailedPrecondition, "Could not open listener on the remote device due to: %s", err)
	}
	go s.forward(listener)
	tcpAddr := listener.Addr().(*net.TCPAddr)
	return tcpAddr.IP.String(), int32(tcpAddr.Port), nil
}

func (s *SSHTunnel) forward(listener net.Listener) {
	for {
		// Open a connection to LocalService.
		localConn, err := s.NetConnPool.Get(s.GetLocalServiceAddr())
		if err != nil {
			panic(fmt.Sprintf("Could not dial into local service due to: %s", err))
		}
		remoteConn, err := listener.Accept()
		s.NetConnPool.Put(s.GetRemoteServiceAddr(), remoteConn)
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
