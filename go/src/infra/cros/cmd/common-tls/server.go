// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"net"
	"strings"
	"sync"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/chromiumos/config/go/api/test/tls/dependencies/longrunning"
	"golang.org/x/crypto/ssh"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/cros/cmd/common-tls/internal/sshpool"
)

type server struct {
	tls.UnimplementedCommonServer
	grpcServ *grpc.Server
	// wiringConn is a connection to the wiring service.
	wiringConn *grpc.ClientConn
	clientPool *sshpool.Pool
	sshConfig  *ssh.ClientConfig
	lroMgr     *lroManager
}

func newServer(c *grpc.ClientConn, sshConfig *ssh.ClientConfig) server {
	return server{
		grpcServ:   grpc.NewServer(),
		wiringConn: c,
		sshConfig:  sshConfig,
	}
}

func (s *server) Serve(l net.Listener) error {
	s.clientPool = sshpool.New(s.sshConfig)
	defer s.clientPool.Close()
	s.lroMgr = newLROManager()
	defer s.lroMgr.Close()

	tls.RegisterCommonServer(s.grpcServ, s)
	longrunning.RegisterOperationsServer(s.grpcServ, s.lroMgr)
	return s.grpcServ.Serve(l)
}

func (s *server) GracefulStop() {
	s.grpcServ.GracefulStop()
}

func (s *server) Provision(ctx context.Context, req *tls.ProvisionRequest) (*longrunning.Operation, error) {
	op := s.lroMgr.new()
	go s.provision(req, op)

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

	c, err := s.clientPool.Get(addr)
	if err != nil {
		resp.ExitInfo.ErrorMessage = err.Error()
		_ = stream.Send(resp)
		return status.Errorf(codes.FailedPrecondition, fmt.Sprintf("ExecDutCommand %s %#v: %s", req.GetName(), req.GetCommand(), err))
	}
	defer s.clientPool.Put(addr, c)
	session, err := c.NewSession()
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
		resp.ExitInfo.Status = int32(err.Waitmsg.ExitStatus())
		if err.Waitmsg.Signal() != "" {
			resp.ExitInfo.Signaled = true
		}
		resp.ExitInfo.ErrorMessage = err.Error()
	case *ssh.ExitMissingError:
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

func (s *server) FetchCrashes(req *tls.FetchCrashesRequest, stream tls.Common_FetchCrashesServer) error {
	const (
		// Batch size of stdout, stderr - number of bytes to read at a time.
		messageSize = 1024 * 256
		// Largest size of blob or coredumps to include in an individual response.
		protoChunkSize = 1024 * 1024
		// Location of the serializer binary on disk.
		serializerPath = "/usr/local/sbin/crash_serializer"
	)

	ctx := stream.Context()

	addr, err := s.getSSHAddr(ctx, req.Dut)
	if err != nil {
		return status.Errorf(codes.FailedPrecondition, err.Error())
	}

	c, err := s.clientPool.Get(addr)
	if err != nil {
		return status.Errorf(codes.FailedPrecondition, fmt.Sprintf("FetchCrashes %s: %s", req.Dut, err))
	}
	defer s.clientPool.Put(addr, c)
	session, err := c.NewSession()
	if err != nil {
		return status.Errorf(codes.FailedPrecondition, fmt.Sprintf("FetchCrashes %s: %s", req.Dut, err))
	}

	// Reading stdout of session and stream to client.
	stdoutReader, stdoutReaderErr := session.StdoutPipe()
	if stdoutReaderErr != nil {
		return status.Errorf(codes.FailedPrecondition, fmt.Sprintf("FetchCrashes %s: %s", req.Dut, stdoutReaderErr))
	}

	var stderr bytes.Buffer
	session.Stderr = &stderr

	args := []string{fmt.Sprintf("--chunk_size=%d", protoChunkSize)}
	if req.FetchCore {
		args = append(args, "--fetch_coredumps")
	}

	err = session.Start(serializerPath + " " + strings.Join(args, " "))
	if err != nil {
		return status.Errorf(codes.Unavailable, "Failed to run serializer: %s", err.Error())
	}

	sizeBytes := make([]byte, 8)
	sizeRead := 0
	stdout := make([]byte, messageSize)
	crashResp := &tls.FetchCrashesResponse{}
ReadStdout:
	for {
		// First, read the size of the proto.
		for sizeRead < 8 {
			stdoutN, stdoutReaderErr := stdoutReader.Read(sizeBytes[sizeRead:])
			sizeRead += stdoutN
			if stdoutReaderErr != nil {
				if sizeRead == 0 {
					// We've come to the end of the stream -- expected condition.
					break ReadStdout
				}
				// Read only a partial int. Abort.
				return status.Errorf(codes.Unavailable, "Failed to read a size: %s", stdoutReaderErr.Error())
			}
		}
		size64 := binary.BigEndian.Uint64(sizeBytes)
		// Reset the size
		sizeBytes = make([]byte, 8)
		sizeRead = 0
		if size64 > math.MaxInt32 {
			return status.Errorf(codes.Internal, "Size returned (%d) was unexpectedly large. Expected at most %d", size64, math.MaxInt32)
		}

		// Cast to an int to match type returned by len()
		size := int(size64)

		// Next, read the actual proto and parse it.
		var protoBytes []byte
		for len(protoBytes) < size {
			// Read only up until the end of the proto -- don't start reading the _next_ proto.
			upper := len(stdout)
			if size-len(protoBytes) < len(stdout) {
				upper = size - len(protoBytes)
			}
			stdoutN, stdoutReaderErr := stdoutReader.Read(stdout[:upper])
			if stdoutN > 0 {
				protoBytes = append(protoBytes, stdout[:stdoutN]...)
			}
			if stdoutReaderErr != nil {
				if len(protoBytes) < size {
					return status.Errorf(codes.Unavailable, "failed to read complete proto. Read %d bytes but wanted %d. err: %s", len(protoBytes), size, stdoutReaderErr.Error())
				}
				// Else, we just reached the end of the proto -- start to parse it.
				break
			}
		}
		if len(protoBytes) != size {
			// Format is incorrect.
			return status.Errorf(codes.Internal, "Proto size inconsistency. Read %d bytes but proto was only %d bytes", size, len(protoBytes))
		}
		if err := proto.Unmarshal(protoBytes, crashResp); err != nil {
			return status.Errorf(codes.Internal, "Failed to unmarshal proto: %s; %v", err.Error(), protoBytes)
		}
		_ = stream.Send(crashResp)
	}

	if err := session.Wait(); err != nil {
		return status.Errorf(codes.Internal, "crash_serializer failed: %s", err.Error())
	}

	fmt.Println("=============== crash_serializer stderr: ===============")
	fmt.Printf(string(stderr.Bytes()))
	fmt.Println("============== end crash_serializer stderr ==============")

	return nil
}
