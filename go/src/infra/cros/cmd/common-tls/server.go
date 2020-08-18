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
	// Set a timeout for provisioning.
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Hour)
	defer cancel()

	// Create a copy of op to update with lroMgr whether the provisioning
	// finishes/cancels/times out.
	updatedOp := *op

	// Always sets the updatedOp to done and update the Operation with lroMgr.
	defer func() {
		updatedOp.Done = true
		if err := s.lroMgr.updateOperation(op, &updatedOp); err != nil {
			// TODO(kimjae): Redirect this to TLS server's log file.
			fmt.Println(err)
		}
	}()

	// TODO(crbug.com/1077056): Use CacheForDut from TLW server for images that
	// need to be fetched. (e.g. kernel, root, stateful, DLCs, etc)
	var pathPrefix string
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
		return gsURL.String(), nil
	}

	var targetVersion string

	// Verify the incoming request path oneof is valid.
	switch req.GetImage().GetPathOneof().(type) {
	// Requests with gs_path_prefix are in the formats:
	// gs://chromeosreleases/canary-channel/eve/13388.0.0
	// gs://chromeos-image-archive/eve-release/R86-13388.0.0
	case *tls.ProvisionRequest_ChromeOSImage_GsPathPrefix:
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

	type job struct {
		Name string
		Func func() *longrunning.Operation_Error
	}
	var pipeline []job

	// Get the current OS version.
	if version, err := getOSVersion(c); err != nil {
		updatedOp.Result = createOperationError(
			codes.Aborted,
			"Failed to get the OS version from DUT",
			tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
		return
		// Only provision the OS of the DUT if it's not on the requested version.
	} else if version != targetVersion {
		// Get the kernel and root partitions to update.
		partitions, err := getPartitionsToUpdate(c)
		if err != nil {
			updatedOp.Result = createOperationError(
				codes.Aborted,
				"Failed to get kernel and root partitions to update",
				tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
			return
		}

		pipeline = append(pipeline,
			job{
				Name: "StopSystemDaemons",
				Func: func() *longrunning.Operation_Error {
					if stopSystemDaemons(c) != nil {
						return createOperationError(
							codes.Aborted,
							"Failed to stop system daemons",
							tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
					}
					return nil
				},
			},
			job{
				Name: "ProvisionOS",
				Func: func() *longrunning.Operation_Error {
					version, err := getOSVersion(c)
					if err != nil {
						return createOperationError(
							codes.Aborted,
							"Failed to get the OS version from DUT",
							tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
					}
					// Only provision the DUT if it's not on the requested version.
					if version != targetVersion {
						if len(provisionOS(c, pathPrefix, partitions)) > 0 {
							return createOperationError(
								codes.Aborted,
								"Failed to provision the OS",
								tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
						}
					}
					return nil
				},
			},
			job{
				Name: "SetNextKernel",
				Func: func() *longrunning.Operation_Error {
					if setNextKernel(c, partitions) != nil {
						return createOperationError(
							codes.Aborted,
							"Failed to set next kernel",
							tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
					}
					return nil
				},
			},
			job{
				Name: "RebootDUT",
				Func: func() *longrunning.Operation_Error {
					if rebootDUT(c) != nil {
						return createOperationError(
							codes.Aborted,
							"Failed reboot DUT",
							tls.ProvisionResponse_REASON_PROVISIONING_FAILED)
					}
					return nil
				},
			},
			job{
				Name: "VerifyDUT",
				Func: func() *longrunning.Operation_Error {
					if verifyDUT(c) != nil {
						return createOperationError(
							codes.Aborted,
							"DUT unreachable after provisioning",
							tls.ProvisionResponse_REASON_DUT_UNREACHABLE_POST_PROVISION)
					}
					return nil
				},
			})
	}
	// TODO(crbug.com/1077056): Provision DLCs.

	pipelineIdx := 0
	pipelineCh := make(chan error)
	// Start the first in the pipeline of tasks.
	go func() {
		pipelineCh <- nil
	}()

	for {
		select {
		case <-ctx.Done():
			// Wait for the latest running in pipeline to complete.
			select {
			case <-pipelineCh:
				break
			}
			updatedOp.Result = createOperationError(
				codes.DeadlineExceeded,
				"Provisioning timed out",
				tls.ProvisionResponse_REASON_PROVISIONING_TIMEDOUT)
			return
		case <-pipelineCh:
			// Check if the pipeline is exhausted.
			if pipelineIdx == len(pipeline) {
				updatedOp.Result = createOperationResponse()
				return
			}
			job := pipeline[pipelineIdx]
			fmt.Println("Running:", job.Name)
			if result := job.Func(); result != nil {
				updatedOp.Result = result
				return
			}
			go func() {
				pipelineCh <- nil
				pipelineIdx++
			}()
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
