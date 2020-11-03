// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"io"
	"net"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/cros/cmd/fleet-tlw/internal/sshpool"
)

// ConnEndpoint stores address and port of any host.
type ConnEndpoint struct {
	Host string
	Port int32
}

// Returns host address in the format "hostname:port".
func (connEndpoint *ConnEndpoint) String() string {
	return fmt.Sprintf("%s:%d", connEndpoint.Host, connEndpoint.Port)
}

// SSHTunnel to create SSH port forwarding between hosts.
type SSHTunnel struct {
	localService  *ConnEndpoint
	remoteService *ConnEndpoint
	remoteDevice  *ConnEndpoint
}

// GetLocalServiceAddr returns the service address for the service running on
// local system.
func (sshTunnel *SSHTunnel) GetLocalServiceAddr() string {
	return sshTunnel.localService.String()
}

// GetRemoteDeviceAddr returns the address for the remote host.
func (sshTunnel *SSHTunnel) GetRemoteDeviceAddr() string {
	return sshTunnel.remoteDevice.String()
}

// GetRemoteServiceAddr returns the service address for the service running on
// the remote host.
func (sshTunnel *SSHTunnel) GetRemoteServiceAddr() string {
	return sshTunnel.remoteService.String()
}

// SetupDirectTunnel sets up SSH port forwarding between host and remote
// (remoteDevice) so that commands sent to the remote service (remoteService)
// on the remote are forwarded to the local service (localService) running on
// the host.
func (sshTunnel *SSHTunnel) SetupDirectTunnel(clientPool *sshpool.SSHPool) (string, int32, error) {
	// Connect to the DUT.
	dutConn, err := clientPool.Get(sshTunnel.GetRemoteDeviceAddr())
	if err != nil {
		return "", 0, status.Errorf(codes.FailedPrecondition, fmt.Sprintf("SSH address for DUT %s unreachable", sshTunnel.GetRemoteDeviceAddr()))
	}
	clientPool.Put(sshTunnel.GetRemoteDeviceAddr(), dutConn)
	// Listen on remote server port.
	listener, err := dutConn.Listen("tcp", sshTunnel.GetRemoteServiceAddr())
	if err != nil {
		return "", 0, status.Errorf(codes.FailedPrecondition, fmt.Sprintf("Could not open listener on DUT due to: %s", err))
	}
	go sshTunnel.forward(listener)
	tcpAddr := listener.Addr().(*net.TCPAddr)
	return tcpAddr.IP.String(), int32(tcpAddr.Port), nil
}

func (sshTunnel *SSHTunnel) forward(listener net.Listener) {
	for {
		// Open a (local) connection to LocalService.
		localConn, err := net.Dial("tcp", sshTunnel.GetLocalServiceAddr())
		if err != nil {
			panic(fmt.Sprintf("Could not dial into local service due to: %s", err))
		}
		remoteConn, err := listener.Accept()
		if err != nil {
			panic(err)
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
