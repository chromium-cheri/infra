// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"infra/libs/sshtunnel"
	"net"
	"strings"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	"golang.org/x/crypto/ssh"
)

type server struct {
	tls.UnimplementedWiringServer
	sshConfig *ssh.ClientConfig
	tunnel    *sshtunnel.Tunnel
}

func newServer(clientConfig *ssh.ClientConfig) server {
	return server{
		sshConfig: clientConfig,
	}
}

func (s server) Serve(l net.Listener) error {
	server := grpc.NewServer()
	tls.RegisterWiringServer(server, &s)
	return server.Serve(l)
}

func (s server) OpenDutPort(ctx context.Context, req *tls.OpenDutPortRequest) (*tls.OpenDutPortResponse, error) {
	addrs, err := net.LookupHost(req.GetName())
	if err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}
	if len(addrs) == 0 {
		return nil, status.Errorf(codes.NotFound, "no IP addresses found for DUT")
	}
	return &tls.OpenDutPortResponse{
		Address: addrs[0],
		Port:    req.GetPort(),
	}, nil
}

func (s server) ExposePortToDut(ctx context.Context, req *tls.ExposePortToDutRequest) (*tls.ExposePortToDutResponse, error) {
	localServicePort := req.GetLocalPort()
	dutName := req.GetDutName()
	if dutName == "" {
		return nil, status.Errorf(codes.InvalidArgument, "ExposePortToDut: unsupported DutName %s in request", dutName)
	}

	resp, err := s.OpenDutPort(ctx, &tls.OpenDutPortRequest{
		Name: dutName,
		Port: 22,
	})
	if err != nil {
		return nil, status.Errorf(codes.FailedPrecondition, "ExposePortToDut: SSH address for DUT %s unattainable", dutName)
	}

	// Get the IP of the caller of this RPC.
	p, ok := peer.FromContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Aborted, "ExposePortToDut: could not determine IP address of the local service")
	}
	callerAddr, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "ExposePortToDut: could not determine IP address of the local service: %s", err)
	}
	// IPv6 addresses have square brackets around them. SplitHostPort removes
	// these brackets. This may cause problems while trying to establish
	// connections later. So, add the square brackets back.
	if strings.HasPrefix(p.Addr.String(), "[") {
		callerAddr = "[" + callerAddr + "]"
	}
	localService := fmt.Sprintf("%s:%d", callerAddr, localServicePort)
	remoteService := fmt.Sprintf("%s:%d", "127.0.0.1", 0)
	remoteDevice := fmt.Sprintf("%s:%d", resp.GetAddress(), resp.GetPort())
	remoteDeviceClient, err := ssh.Dial("tcp", remoteDevice, s.sshConfig)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "ExposePortToDut: could not connetc to the remote device at %s due to: %s", remoteDevice, err)
	}

	s.tunnel, err = sshtunnel.CreateReverseTunnel(localService, remoteService, remoteDeviceClient)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "ExposePortToDut: Could not set up SSH tunnel due to '%s'", err)
	}
	listenAddress, listenPort := s.tunnel.GetRemoteListenerAddr()

	response := &tls.ExposePortToDutResponse{
		ExposedAddress: listenAddress,
		ExposedPort:    listenPort,
	}
	return response, status.Error(codes.OK, "ExposePortToDut Operation Complete.")
}
