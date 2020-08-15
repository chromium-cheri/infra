// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"golang.org/x/crypto/ssh"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type server struct {
	tls.UnimplementedCommonServer
	// wiringConn is a connection to the wiring service.
	wiringConn *grpc.ClientConn
	clientPool *sshClientPool
	sshConfig  *ssh.ClientConfig
	lroMgr     *lroManager
}

func newServer(c *grpc.ClientConn, sshConfig *ssh.ClientConfig) server {
	return server{
		wiringConn: c,
		sshConfig:  sshConfig,
	}
}

func (s *server) Serve(l net.Listener) error {
	s.clientPool = newSSHClientPool(s.sshConfig)
	defer s.clientPool.Close()
	s.lroMgr = newLROManager()

	server := grpc.NewServer()
	tls.RegisterCommonServer(server, s)
	longrunning.RegisterOperationsServer(server, s.lroMgr)
	return server.Serve(l)
}

func (s *server) provision(req *tls.ProvisionRequest, op *longrunning.Operation) {
	start := time.Now()
	// Set the timeout for provisioning.
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Hour)
	defer cancel()

	// Create a copy of op to update with lroMgr whether the provisioning
	// finishes/cancels/times out.
	updatedOp := *op

	// Always sets the updatedOp to done and update the Operation with lroMgr.
	defer func() {
		updatedOp.Done = true
		s.lroMgr.updateOperation(op, &updatedOp)
	}()

	// Verify the incoming request path oneof is valid.
	var pathPrefix string
	var targetVersion string
	switch req.GetImage().GetPathOneof().(type) {
	// Requests with gs_path_prefix are in the formats:
	// gs://chromeosreleases/canary-channel/eve/13388.0.0
	// gs://chromeos-image-archive/eve-release/R86-13388.0.0
	case *tls.ProvisionRequest_ChromeOSImage_GsPathPrefix:
		// TODO(crbug.com/1077056): Use CacheForDut from TLW Server per images that
		// need to be fetched. (e.g. kernel, root, stateful, DLCs, etc)
		gsPathPrefixToGsCacheURL := func(prefix string) (string, error) {
			tmpGsCacheServer := "http://chromeos6-devserver4:8888/download"
			gsURL, gsURLErr := url.Parse(tmpGsCacheServer)
			if gsURLErr != nil {
				return "", gsURLErr
			}
			u, uErr := url.Parse(prefix)
			if uErr != nil {
				return "", uErr
			}
			gsURL.Path = path.Join(gsURL.Path, u.Host, u.Path)
			fmt.Println("\nURL: ", gsURL.String())
			return gsURL.String(), nil
		}
		gsPathPrefix := req.GetImage().GetGsPathPrefix()
		var err error
		if pathPrefix, err = gsPathPrefixToGsCacheURL(gsPathPrefix); err != nil {
			updatedOp.Result = createOperationError(
				codes.InvalidArgument,
				"Bad ProvisionRequest_ChromeOSImage_GsPathPrefix in request",
				tls.ProvisionResponse_REASON_INVALID_REQUEST)
			return
		}
		if targetVersion, err = gsPathPrefixToCrOSVersion(gsPathPrefix); err != nil {
			updatedOp.Result = createOperationError(
				codes.InvalidArgument,
				"Bad ProvisionRequest_ChromeOSImage_GsPathPrefix in request",
				tls.ProvisionResponse_REASON_INVALID_REQUEST)
			return
		}
		if targetVersion == "" {}
	default:
		updatedOp.Result = createOperationError(
			codes.InvalidArgument,
			"Unsupported isProvisionRequest_ChromeOSImage_PathOneof in request",
			tls.ProvisionResponse_REASON_INVALID_REQUEST)
		return
	}

	// Verify that the DUT is reachable.
	addr, err := s.getSSHAddr(ctx, req.GetName())
	if err != nil {
		updatedOp.Result = createOperationError(
			codes.FailedPrecondition,
			"DUT SSH address unattainable prior to provisioning",
			tls.ProvisionResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION)
		return
	}
	var c *ssh.Client
	clientOk := false
	defer func() {
		if c == nil {
			return
		}
		if clientOk {
			s.clientPool.Put(addr, c)
		} else {
			go c.Close()
		}
	}()
	// Retry once, in case we get a bad SSH client out of the pool.
	for i := 0; i < 2; i++ {
		c, err = s.clientPool.Get(addr)
		if err != nil {
			updatedOp.Result = createOperationError(
				codes.FailedPrecondition,
				"DUT unreachable prior to provisioning",
				tls.ProvisionResponse_REASON_DUT_UNREACHABLE_PRE_PROVISION)
			return
		}
		session, err := c.NewSession()
		if err != nil {
			// This client is probably bad, so close and stop using it.
			go c.Close()
			continue
		}
		session.Close()
		break
	}

	// Get the kernel and root partitions to update.
	partitions, err := getPartitionsToUpdate(c)
	if err != nil {
		updatedOp.Result = createOperationError(
			codes.Aborted,
			"Failed to get kernel and root partitions to update",
			tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
		return
	}

	defer func() {
		fmt.Println("Took: ", time.Since(start))
	}()

	stopSystemDaemonsCh := make(chan error)
	provisionOSCh := make(chan error)
	provisionDLCsCh := make(chan error)
	setNextKernelCh := make(chan error)
	rebootDUTCh := make(chan error)
	verifyDUTCh := make(chan error)

	// Start the first in the pipeline of actions.
	go func() {
		stopSystemDaemonsCh <- nil
	}()
	for {
		select {
		case <-ctx.Done():
			updatedOp.Result = createOperationError(
				codes.DeadlineExceeded,
				"Provisioning timed out",
				tls.ProvisionResponse_REASON_PROVISIONING_TIMEDOUT)
			return
		case <-stopSystemDaemonsCh:
			fmt.Println("stopSystemDaemons")
			if stopSystemDaemons(c) != nil {
				updatedOp.Result = createOperationError(
					codes.Aborted,
					"Failed to stop system daemons",
					tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
				return
			}
			go func() {
				provisionOSCh <- nil
			}()
		case <-provisionOSCh:
			fmt.Println("provisionOS")
			if len(provisionOS(c, pathPrefix, partitions)) > 0 {
				updatedOp.Result = createOperationError(
					codes.Aborted,
					"Failed to provision the OS",
					tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
				return
			}
			go func() {
				provisionDLCsCh <- nil
			}()
		case <-provisionDLCsCh:
			fmt.Println("privisionDLCs")
			go func() {
				setNextKernelCh <- nil
			}()
		case <-setNextKernelCh:
			fmt.Println("setNextKernelCh")
			if setNextKernel(c, partitions) != nil {
				updatedOp.Result = createOperationError(
					codes.Aborted,
					"Failed to set next kernel",
					tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
				return
			}
			go func() {
				rebootDUTCh <- nil
			}()
		case <-rebootDUTCh:
			fmt.Println("rebootDUT")
			if rebootDUT(c) != nil {
				updatedOp.Result = createOperationError(
					codes.Aborted,
					"Failed reboot DUT",
					tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
				return
			}
			go func() {
				verifyDUTCh <- nil
			}()
		case <-verifyDUTCh:
			fmt.Println("verifyDUT")
			if verifyDUT(c) != nil {
				updatedOp.Result = createOperationError(
					codes.Aborted,
					"DUT unreachable after provisioning",
					tls.ProvisionResponse_REASON_DUT_UNREACHABLE_POST_PROVISION)
			}
			// TODO: set response
			return
		}
	}
}

func (s *server) Provision(ctx context.Context, req *tls.ProvisionRequest) (*longrunning.Operation, error) {
	op := s.lroMgr.newOperation()
	defer func() {
		// Launch the provisioning in a goroutine.
		go s.provision(req, op)
	}()
	return op, status.Error(codes.OK, "Provisioning started")
}

func (s *server) ExecDutCommand(req *tls.ExecDutCommandRequest, stream tls.Common_ExecDutCommandServer) error {
	// Batch size of stdout, stderr.
	const messageSize = 5000

	ctx := stream.Context()

	resp := &tls.ExecDutCommandResponse{
		ExitInfo: &tls.ExecDutCommandResponse_ExitInfo{
			Started: false,
			Status:  255,
		},
	}

	addr, err := s.getSSHAddr(ctx, req.GetName())

	if err != nil {
		resp.ExitInfo.ErrorMessage = err.Error()
		stream.Send(resp)
		return status.Errorf(codes.FailedPrecondition, err.Error())
	}

	var c *ssh.Client
	clientOk := false
	defer func() {
		if c == nil {
			return
		}
		if clientOk {
			s.clientPool.Put(addr, c)
		} else {
			go c.Close()
		}
	}()

	var session *ssh.Session

	// Retry once, in case we get a bad SSH client out of the pool.
	for i := 0; i < 2; i++ {
		c, err = s.clientPool.Get(addr)
		if err != nil {
			resp.ExitInfo.ErrorMessage = err.Error()
			_ = stream.Send(resp)
			return status.Errorf(codes.FailedPrecondition, fmt.Sprintf("ExecDutCommand %s %#v: %s", req.GetName(), req.GetCommand(), err))
		}
		session, err = c.NewSession()
		if err != nil {
			// This client is probably bad, so close and stop using it.
			go c.Close()
			continue
		}
		break
	}

	if err != nil {
		resp.ExitInfo.ErrorMessage = err.Error()
		_ = stream.Send(resp)
		return status.Errorf(codes.FailedPrecondition, fmt.Sprintf("ExecDutCommand %s %#v: %s", req.GetName(), req.GetCommand(), err))
	}

	var wg sync.WaitGroup
	defer wg.Wait()

	// Reading stdout of session and stream to client.
	stdoutReader, stdoutReaderErr := session.StdoutPipe()
	if stdoutReaderErr != nil {
		return status.Errorf(codes.FailedPrecondition, fmt.Sprintf("ExecDutCommand %s %#v: %s", req.GetName(), req.GetCommand(), stdoutReaderErr))
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		stdout := make([]byte, messageSize)
		stdoutResp := &tls.ExecDutCommandResponse{}
		for {
			stdoutN, stdoutReaderErr := stdoutReader.Read(stdout)
			if stdoutN > 0 {
				stdoutResp.Stdout = stdout[:stdoutN]
				_ = stream.Send(stdoutResp)
			}
			if stdoutReaderErr != nil {
				break
			}
		}
	}()

	// Reading stderr of session and stream to client.
	stderrReader, stderrReaderErr := session.StderrPipe()
	if stderrReaderErr != nil {
		return status.Errorf(codes.FailedPrecondition, fmt.Sprintf("ExecDutCommand %s %#v: %s", req.GetName(), req.GetCommand(), stderrReaderErr))
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		stderr := make([]byte, messageSize)
		stderrResp := &tls.ExecDutCommandResponse{}
		for {
			stderrN, stderrReaderErr := stderrReader.Read(stderr)
			if stderrN > 0 {
				stderrResp.Stderr = stderr[:stderrN]
				_ = stream.Send(stderrResp)
			}
			if stderrReaderErr != nil {
				break
			}
		}
	}()

	defer session.Close()

	args := req.GetArgs()
	if len(args) == 0 {
		err = session.Run(req.GetCommand())
	} else {
		err = session.Run(req.GetCommand() + " " + strings.Join(args, " "))
	}

	resp.ExitInfo.Started = true

	switch err := err.(type) {
	case nil:
		resp.ExitInfo.Status = 0
	case *ssh.ExitError:
		clientOk = true
		resp.ExitInfo.Status = int32(err.Waitmsg.ExitStatus())
		if err.Waitmsg.Signal() != "" {
			resp.ExitInfo.Signaled = true
		}
		resp.ExitInfo.ErrorMessage = err.Error()
	case *ssh.ExitMissingError:
		clientOk = true
		resp.ExitInfo.ErrorMessage = err.Error()
	default:
		resp.ExitInfo.ErrorMessage = err.Error()
	}

	_ = stream.Send(resp)

	return nil
}

// getSSHAddr returns the SSH address to use for the DUT, through the wiring service.
func (s *server) getSSHAddr(ctx context.Context, name string) (string, error) {
	c := tls.NewWiringClient(s.wiringConn)
	resp, err := c.OpenDutPort(ctx, &tls.OpenDutPortRequest{
		Name: name,
		Port: 22,
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%d", resp.GetAddress(), resp.GetPort()), nil
}
