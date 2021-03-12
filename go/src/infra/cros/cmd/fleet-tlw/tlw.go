// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"strconv"
	"time"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	"golang.org/x/crypto/ssh"

	"infra/cros/cmd/fleet-tlw/internal/backend"
	"infra/cros/cmd/fleet-tlw/internal/sshproxyenv"
	"infra/libs/lro"
	"infra/libs/sshpool"
)

type tlwServer struct {
	tls.UnimplementedWiringServer
	lroMgr    *lro.Manager
	tMgr      *tunnelManager
	dPool     *sshpool.Pool
	pPool     *sshpool.Pool
	cFrontend *backend.Frontend
}

func newTLWServer(e backend.Environment) *tlwServer {
	s := &tlwServer{
		lroMgr:    lro.New(),
		dPool:     sshpool.New(getSSHClientConfig()),
		pPool:     sshpool.New(getSSHClientConfigForProxy()),
		tMgr:      newTunnelManager(),
		cFrontend: backend.NewFrontend(e),
	}
	return s
}

func (s *tlwServer) registerWith(g *grpc.Server) {
	tls.RegisterWiringServer(g, s)
	longrunning.RegisterOperationsServer(g, s.lroMgr)
}

// Close closes all open server resources.
func (s *tlwServer) Close() {
	s.tMgr.Close()
	s.dPool.Close()
	s.pPool.Close()
	s.lroMgr.Close()
}

func (s *tlwServer) OpenDutPort(ctx context.Context, req *tls.OpenDutPortRequest) (*tls.OpenDutPortResponse, error) {
	addr, err := lookupHost(req.GetName())
	if err != nil {
		return nil, status.Errorf(codes.NotFound, err.Error())
	}
	return &tls.OpenDutPortResponse{
		Address: addr,
		Port:    req.GetPort(),
	}, nil
}

func (s *tlwServer) ExposePortToDut(ctx context.Context, req *tls.ExposePortToDutRequest) (*tls.ExposePortToDutResponse, error) {
	localServicePort := req.GetLocalPort()
	dutName := req.GetDutName()
	requireRemoteProxy := req.GetRequireRemoteProxy()
	if dutName == "" {
		return nil, status.Errorf(codes.InvalidArgument, "DutName cannot be empty")
	}
	callerIP, err := getCallerIP(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, err.Error())
	}
	localService := net.JoinHostPort(callerIP, strconv.Itoa(int(localServicePort)))
	remoteDeviceClient, err := s.connectToRemoveDevice(dutName, requireRemoteProxy)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, err.Error())
	}
	t, err := s.tMgr.NewTunnel(localService, "127.0.0.1:0", remoteDeviceClient)
	if err != nil {
		return nil, status.Errorf(codes.Aborted, "Error setting up SSH tunnel: %s", err)
	}
	listenAddr := t.RemoteAddr().(*net.TCPAddr)
	exposedAddr := listenAddr.IP.String()
	if requireRemoteProxy {
		exposedAddr, _, err = net.SplitHostPort(remoteDeviceClient.RemoteAddr().String())
		if err != nil {
			return nil, status.Errorf(codes.Aborted, "Error splitting remote addr: %s", err)
		}
	}
	response := &tls.ExposePortToDutResponse{
		ExposedAddress: exposedAddr,
		ExposedPort:    int32(listenAddr.Port),
	}
	return response, nil
}

func (s *tlwServer) connectToRemoveDevice(dutName string, proxyMode bool) (*ssh.Client, error) {
	dutIP, err := lookupHost(dutName)
	if err != nil {
		return nil, err
	}
	if !proxyMode {
		addr := net.JoinHostPort(dutIP, "22")
		remoteDeviceClient, err := s.dPool.Get(addr)
		if err != nil {
			return nil, err
		}
		return remoteDeviceClient, nil
	}
	env := sshproxyenv.NewSSHProxyServerEnv()
	fe := backend.NewFrontend(env)
	backendIP, err := fe.AssignBackend(dutIP)
	if err != nil {
		return nil, err
	}
	addr := net.JoinHostPort(backendIP, "2222")
	remoteDeviceClient, err := s.pPool.Get(addr)
	if err != nil {
		return nil, err
	}
	return remoteDeviceClient, nil
}

func (s *tlwServer) CacheForDut(ctx context.Context, req *tls.CacheForDutRequest) (*longrunning.Operation, error) {
	rawURL := req.GetUrl()
	if rawURL == "" {
		return nil, status.Errorf(codes.InvalidArgument, fmt.Sprintf("CacheForDut: unsupported url %s in request", rawURL))
	}
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, fmt.Sprintf("CacheForDut: unsupported url %s in request", rawURL))
	}
	dutName := req.GetDutName()
	if dutName == "" {
		return nil, status.Errorf(codes.InvalidArgument, fmt.Sprintf("CacheForDut: unsupported DutName %s in request", dutName))
	}
	addr, err := lookupHost(dutName)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, fmt.Sprintf("CacheForDut: lookup IP of %q: %s", dutName, err.Error()))
	}
	log.Printf("CacheForDut: the IP of %q is %q", dutName, addr)
	op := s.lroMgr.NewOperation()
	go s.cache(context.TODO(), parsedURL, addr, op.Name)
	return op, status.Error(codes.OK, "Started: CacheForDut Operation.")
}

// cache implements the logic for the CacheForDut method and runs as a goroutine.
func (s *tlwServer) cache(ctx context.Context, parsedURL *url.URL, addr, opName string) {
	log.Printf("CacheForDut: Started Operation = %v", opName)

	path := fmt.Sprintf("%s%s", parsedURL.Host, parsedURL.Path)
	cs, err := s.cFrontend.AssignBackend(addr, path)
	if err != nil {
		log.Printf("CacheForDut: %s", err)
	}

	u := fmt.Sprintf("%s/%s", cs, path)
	if err := s.lroMgr.SetResult(opName, &tls.CacheForDutResponse{Url: u}); err != nil {
		log.Printf("CacheForDut: failed while updating result: %s", err)
	}
	log.Printf("CacheForDut: Operation Completed = %v", opName)
}

// lookupHost is a helper function that looks up the IP address of the provided
// host by using the local resolver.
func lookupHost(hostname string) (string, error) {
	addrs, err := net.LookupHost(hostname)
	if err != nil {
		return "", err
	}
	if len(addrs) == 0 {
		return "", fmt.Errorf("No IP addresses found for %s", hostname)
	}
	return addrs[0], nil
}

// getCallerIP gets the peer IP address from the provide context.
func getCallerIP(ctx context.Context) (string, error) {
	p, ok := peer.FromContext(ctx)
	if !ok {
		return "", fmt.Errorf("Error determining IP address")
	}
	callerIP, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		return "", fmt.Errorf("Error determining IP address: %s", err)
	}
	return callerIP, nil
}

func getSSHClientConfig() *ssh.ClientConfig {
	return &ssh.ClientConfig{
		User:            "root",
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(sshSigner)},
	}
}

func getSSHClientConfigForProxy() *ssh.ClientConfig {
	return &ssh.ClientConfig{
		User:            "chromeos-test",
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(sshSignerForProxy)},
	}
}
