// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"net"
	"strconv"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	"golang.org/x/crypto/ssh"
)

const (
	sshPort       = "22"
	localhostAddr = "127.0.0.1"
	dynamicPort   = "0"
)

type server struct {
	tls.UnimplementedWiringServer

	sshConfig *ssh.ClientConfig
	tMgr      *TunnelManager
}

func newServer(clientConfig *ssh.ClientConfig) server {
	s := server{
		sshConfig: clientConfig,
	}
	return s
}

func (s server) Serve(l net.Listener) error {
	server := grpc.NewServer()
	tls.RegisterWiringServer(server, &s)
	s.tMgr = NewTunnelManager()
	defer s.tMgr.Close()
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
		return nil, status.Errorf(codes.InvalidArgument, "ExposePortToDut: DutName cannot be empty")
	}
	addrs, err := net.LookupHost(dutName)
	if err != nil || len(addrs) == 0 {
		return nil, status.Errorf(codes.FailedPrecondition, "ExposePortToDut: SSH address for DUT %s unattainable", dutName)
	}
	// Get the IP of the caller of this RPC.
	p, ok := peer.FromContext(ctx)
	if !ok {
		return nil, status.Errorf(codes.Aborted, "ExposePortToDut: Error determining IP address of the local service")
	}
	callerAddr, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "ExposePortToDut: Error determining IP address of local service: %s", err)
	}
	localService := net.JoinHostPort(callerAddr, strconv.Itoa(int(localServicePort)))
	remoteService := net.JoinHostPort(localhostAddr, dynamicPort)
	remoteDevice := net.JoinHostPort(addrs[0], sshPort)
	remoteDeviceClient, err := ssh.Dial("tcp", remoteDevice, s.sshConfig)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "ExposePortToDut: Error connecting to %s: %s", remoteDevice, err)
	}
	t, err := s.tMgr.Get(localService, remoteService, remoteDeviceClient)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "ExposePortToDut: Errot setting up SSH tunnel: %s", err)
	}
	listenAddr := t.RemoteAddr()
	response := &tls.ExposePortToDutResponse{
		ExposedAddress: listenAddr.(*net.TCPAddr).IP.String(),
		ExposedPort:    int32(listenAddr.(*net.TCPAddr).Port),
	}
	return response, status.Error(codes.OK, "ExposePortToDut Operation Complete.")
}
