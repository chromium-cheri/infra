// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"net"
	"strconv"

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
	tMgr      *tunnelManager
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
	s.tMgr = newTunnelManager()
	defer s.tMgr.Close()
	return server.Serve(l)
}

func (s server) OpenDutPort(ctx context.Context, req *tls.OpenDutPortRequest) (*tls.OpenDutPortResponse, error) {
	addrs, err := lookupHost(req.GetName())
	if err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}
	return &tls.OpenDutPortResponse{
		Address: addrs[0],
		Port:    req.GetPort(),
	}, nil
}

func (s server) ExposePortToDut(ctx context.Context, req *tls.ExposePortToDutRequest) (*tls.ExposePortToDutResponse, error) {
	const (
		sshPort       = "22"
		localhostAddr = "127.0.0.1"
		dynamicPort   = "0"
	)
	localServicePort := req.GetLocalPort()
	dutName := req.GetDutName()
	if dutName == "" {
		return nil, status.Errorf(codes.InvalidArgument, "ExposePortToDut: DutName cannot be empty")
	}
	addrs, err := lookupHost(dutName)
	if err != nil {
		return nil, status.Errorf(codes.FailedPrecondition, err.Error())
	}
	callerAddr, err := getCallerIP(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, err.Error())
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
		return nil, status.Errorf(codes.Aborted, "ExposePortToDut: Error setting up SSH tunnel: %s", err)
	}
	listenAddr := t.RemoteAddr().(*net.TCPAddr)
	response := &tls.ExposePortToDutResponse{
		ExposedAddress: listenAddr.IP.String(),
		ExposedPort:    int32(listenAddr.Port),
	}
	return response, nil
}

// lookupHost is a helper function that looks up the IP address of the provided
// host by using the local resolver.
func lookupHost(hostname string) ([]string, error) {
	addrs, err := net.LookupHost(hostname)
	if err != nil {
		return nil, fmt.Errorf("SSH address for %s unattainable", hostname)
	}
	if len(addrs) == 0 {
		return nil, fmt.Errorf("No IP addresses found for %s", hostname)
	}
	return addrs, nil
}

// getCallerIP gets the peer IP address from the provide context.
func getCallerIP(ctx context.Context) (string, error) {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return "", fmt.Errorf("Error determining IP address")
	}
	callerAddr, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		return "", fmt.Errorf("Error determining IP address: %s", err)
	}
	return callerAddr, nil
}
