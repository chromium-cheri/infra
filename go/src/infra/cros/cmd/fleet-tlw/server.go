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
	"google.golang.org/grpc/status"

	"infra/cros/cmd/fleet-tlw/internal/sshpool"
)

type server struct {
	tls.UnimplementedWiringServer
	wiringConn *grpc.ClientConn
	clientPool *sshpool.SSHPool
	sshConfig  *ssh.ClientConfig
}

func newServer(c *grpc.ClientConn, sshConfig *ssh.ClientConfig) server {
	return server{
		wiringConn: c,
		sshConfig:  sshConfig,
	}
}

func (s server) Serve(l net.Listener) error {
	server := grpc.NewServer()
	tls.RegisterWiringServer(server, &s)
	// Create new SSH client pool.
	s.clientPool = sshpool.New(s.sshConfig)
	defer s.clientPool.Close()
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
	localPort := req.GetLocalPort()
	dutName := req.GetDutName()
	if dutName == "" {
		return nil, status.Errorf(codes.InvalidArgument, fmt.Sprintf("ExposePortToDut: unsupported DutName %s in request", dutName))
	}

	// Verify that the DUT is reachable.
	c := tls.NewWiringClient(s.wiringConn)
	resp, err := c.OpenDutPort(ctx, &tls.OpenDutPortRequest{
		Name: dutName,
		Port: 22,
	})
	if err != nil {
		return nil, status.Errorf(codes.FailedPrecondition, fmt.Sprintf("ExposePortToDut: SSH address for DUT %s unattainable", dutName))
	}

	sshTunnel := &SSHTunnel{
		localService: &ConnEndpoint{
			Host: "127.0.0.1",
			Port: localPort,
		},
		remoteService: &ConnEndpoint{
			Host: "127.0.0.1",
			Port: 0,
		},
		remoteDevice: &ConnEndpoint{
			Host: resp.GetAddress(),
			Port: resp.GetPort(),
		},
	}
	listenAddress, listenPort, err := sshTunnel.SetupDirectTunnel(s.clientPool)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, fmt.Sprintf("ExposePortToDut: Could not set up SSH tunnel due to %s", err))
	}

	response := &tls.ExposePortToDutResponse{
		ExposedAddress: listenAddress,
		ExposedPort:    listenPort,
	}
	return response, status.Error(codes.OK, "ExposePortToDut Operation Complete.")
}
