// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package rpc_services

import (
	"context"
	"syscall"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
)

func getDiskSpace(path string) (total, free, used uint64, err error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return 0, 0, 0, err
	}

	// Get total bytes
	total = stat.Blocks * uint64(stat.Bsize)

	// Get free bytes
	free = stat.Bfree * uint64(stat.Bsize)

	return total, free, total - free, nil

}

func (s *SatlabRpcServiceServer) DiskSpace(ctx context.Context, in *pb.DiskSpaceRequest) (*pb.DiskSpaceResponse, error) {
	path := "/"
	total, free, used, err := getDiskSpace(path)
	if err != nil {
		return nil, err
	}

	return &pb.DiskSpaceResponse{
		Total: total,
		Free:  free,
		Used:  used,
	}, nil
}
