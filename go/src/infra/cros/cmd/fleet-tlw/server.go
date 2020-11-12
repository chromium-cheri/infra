// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"net"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"golang.org/x/crypto/ssh"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	"infra/libs/net/connpool"
	"infra/libs/net/listenerpool"
	"infra/libs/ssh/sshpool"
	"infra/libs/ssh/sshtunnel"
)

type server struct {
	tls.UnimplementedWiringServer
	clientPool      *sshpool.SSHPool
	netConnPool     *connpool.ConnPool
	netListenerPool *listenerpool.ListenerPool
	sshConfig       *ssh.ClientConfig
}

func newServer(sshConfig *ssh.ClientConfig) server {
	return server{
		sshConfig: sshConfig,
	}
}

func (s server) Serve(l net.Listener) error {
	server := grpc.NewServer()
	tls.RegisterWiringServer(server, &s)
	// Create new ssh.Client, net.Conn, and net.Listener pools.
	s.clientPool = sshpool.New(s.sshConfig)
	defer s.clientPool.Close()
	s.netConnPool = connpool.New()
	defer s.netConnPool.Close()
	s.netListenerPool = listenerpool.New()
	defer s.netListenerPool.Close()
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

	sshTunnel := &sshtunnel.SSHTunnel{
		LocalService: &sshtunnel.ConnEndpoint{
			Addr: fmt.Sprintf("%s:%d", callerAddr, localServicePort),
		},
		RemoteService: &sshtunnel.ConnEndpoint{
			Addr: fmt.Sprintf("%s:%d", "127.0.0.1", 0),
		},
		RemoteDevice: &sshtunnel.ConnEndpoint{
			Addr: fmt.Sprintf("%s:%d", resp.GetAddress(), resp.GetPort()),
		},
		SSHClientPool:   s.clientPool,
		NetConnPool:     s.netConnPool,
		NetListenerPool: s.netListenerPool,
	}
	listenAddress, listenPort, err := sshTunnel.CreateReverseTunnel()
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "ExposePortToDut: Could not set up SSH tunnel due to %s", err)
	}

	response := &tls.ExposePortToDutResponse{
		ExposedAddress: listenAddress,
		ExposedPort:    listenPort,
	}
	return response, status.Error(codes.OK, "ExposePortToDut Operation Complete.")
}
