// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package rpc_services

import (
	"context"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"

	"go.chromium.org/infra/cros/satlab/common/satlabcommands"
	"go.chromium.org/infra/cros/satlab/common/topology"
)

func (s *SatlabRpcServiceServer) GetTopology(ctx context.Context, in *pb.GetTopologyRequest) (*pb.GetTopologyResponse, error) {
	satlabID, err := satlabcommands.GetDockerHostBoxIdentifier(ctx, s.commandExecutor)
	if err != nil {
		return nil, err
	}

	req := topology.GetTopology{
		SatlabID: satlabID,
		Hostname: in.GetHostname(),
	}

	resp, err := req.TriggerRun(ctx, s.commandExecutor)
	if err != nil {
		return nil, err
	}

	return &pb.GetTopologyResponse{PasitHost: resp}, nil
}

func (s *SatlabRpcServiceServer) AddTopology(ctx context.Context, in *pb.AddTopologyRequest) (*pb.AddTopologyResponse, error) {
	satlabID, err := satlabcommands.GetDockerHostBoxIdentifier(ctx, s.commandExecutor)
	if err != nil {
		return nil, err
	}

	req := topology.AddTopology{
		SatlabID:     satlabID,
		Hostname:     in.GetHostname(),
		TopologyPath: in.GetPath(),
	}

	if err := req.TriggerRun(ctx, s.commandExecutor); err != nil {
		return nil, err
	}

	return &pb.AddTopologyResponse{}, nil
}

func (s *SatlabRpcServiceServer) DeleteTopology(ctx context.Context, in *pb.DeleteTopologyRequest) (*pb.DeleteTopologyResponse, error) {
	satlabID, err := satlabcommands.GetDockerHostBoxIdentifier(ctx, s.commandExecutor)
	if err != nil {
		return nil, err
	}

	req := topology.AddTopology{
		SatlabID: satlabID,
		Hostname: in.GetHostname(),
	}

	if err := req.TriggerRun(ctx, s.commandExecutor); err != nil {
		return nil, err
	}

	return &pb.DeleteTopologyResponse{}, nil
}
