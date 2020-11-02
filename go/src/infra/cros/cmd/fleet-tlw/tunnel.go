// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"infra/cros/cmd/fleet-tlw/internal/sshpool"
	"io"
	"log"
	"net"
	"strconv"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ConnEndpoint struct {
	Host string
	Port int32
}

func (connEndpoint *ConnEndpoint) String() string {
	return fmt.Sprintf("%s:%d", connEndpoint.Host, connEndpoint.Port)
}

type SSHTunnel struct {
	localService        *ConnEndpoint
	remoteService       *ConnEndpoint
	remoteDeviceMachine *ConnEndpoint
}

func (sshTunnel *SSHTunnel) GetLocalServiceAddr() string {
	return sshTunnel.localService.String()
}

func (sshTunnel *SSHTunnel) GetRemoteDeviceAddr() string {
	return sshTunnel.remoteDeviceMachine.String()
}

func (sshTunnel *SSHTunnel) GetRemoteServiceAddr() string {
	return sshTunnel.remoteService.String()
}

func (sshTunnel *SSHTunnel) SetupDirectTunnel(clientPool *sshpool.SSHPool) (string, int32, error) {

	// Connect to the DUT.
	dutConn, err := clientPool.Get(sshTunnel.GetRemoteDeviceAddr())
	if err != nil {
		return "", 0, status.Errorf(codes.FailedPrecondition, fmt.Sprintf("ExposePortToDut: SSH address for DUT %s unreachable", sshTunnel.GetRemoteDeviceAddr()))
	}
	clientPool.Put(sshTunnel.GetRemoteDeviceAddr(), dutConn)

	// Listen on remote server port
	listener, err := dutConn.Listen("tcp", sshTunnel.GetRemoteServiceAddr())
	if err != nil {
		log.Fatalln(fmt.Printf("Listen open port ON DUT error: %s", err))
	}
	go sshTunnel.forward(listener)

	splitStr := strings.Split(listener.Addr().String(), ":")
	listenAddr := splitStr[0]
	listenPort, err := strconv.Atoi(splitStr[1])
	if err != nil {
		log.Fatalln(fmt.Printf("Could not determine the service port on the DUT: %s", err))
	}
	return listenAddr, int32(listenPort), nil

}

func (sshTunnel *SSHTunnel) forward(listener net.Listener) {
	for {
		// Open a (local) connection to localEndpoint whose content will be forwarded so serverEndpoint
		local, err := net.Dial("tcp", sshTunnel.GetLocalServiceAddr())
		if err != nil {
			log.Fatalln(fmt.Printf("Dial INTO local service error: %s", err))
		}
		client, err := listener.Accept()
		if err != nil {
			log.Fatalln(err)
		}

		// Copy localConn.Reader to sshConn.Writer
		go func() {
			_, err := io.Copy(local, client)
			if err != nil {
				log.Fatalf("io.Copy failed: %v", err)
			}
		}()

		// Copy sshConn.Reader to localConn.Writer
		go func() {
			_, err := io.Copy(client, local)
			if err != nil {
				log.Fatalf("io.Copy failed: %v", err)
			}
		}()
	}
}
