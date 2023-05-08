// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build windows

package reproxyexec

import (
	"context"
	"net"
	"strings"

	winio "github.com/Microsoft/go-winio"
	"google.golang.org/grpc"
)

const (
	pipePrefix   = `\\.\pipe\`
	pipeProtocol = "pipe://"
)

// DialContext connects to the serverAddress for grpc.
// if serverAddr is `pipe://<addr>`, it connects to named pipe (`\\.\\pipe\<addr>`).
func DialContext(ctx context.Context, serverAddr string) (*grpc.ClientConn, error) {
	if strings.HasPrefix(serverAddr, pipeProtocol) {
		return dialPipe(ctx, strings.TrimPrefix(serverAddr, pipeProtocol))
	}
	return grpc.DialContext(
		ctx,
		serverAddr,
		grpc.WithInsecure(),
		// Ensure blocking due to flaky reproxy behavior http://tg/639661.
		grpc.WithBlock())
}

func dialPipe(ctx context.Context, pipe string) (*grpc.ClientConn, error) {
	addr := pipePrefix + pipe
	return grpc.DialContext(
		ctx,
		addr,
		grpc.WithInsecure(),
		// Ensure blocking due to flaky reproxy behavior http://tg/639661.
		grpc.WithBlock(),
		grpc.WithMaxMsgSize(grpcMaxMsgSize),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return winio.DialPipeContext(ctx, addr)
		}))
}
