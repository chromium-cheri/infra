// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build windows

package reproxyexec

import (
	"context"

	"google.golang.org/grpc"
)

const (
	pipeProtocol = "pipe://"
)

// DialContext connects to the serverAddress for grpc.
// if serverAddr is `pipe://<addr>`, it connects to named pipe (`\\.\\pipe\<addr>`).
func DialContext(ctx context.Context, serverAddr string) (*grpc.ClientConn, error) {
	if strings.HasPrefix(serverAddr, pipeProtocol) {
		return dialPipe(ctx, strings.TrimPrefix(serverAddr, pipeProtocol))
	}
	return grpc.DialContext(ctx, serverAddr, grpc.WithInsecure(), grpc.WithBlock())
}
