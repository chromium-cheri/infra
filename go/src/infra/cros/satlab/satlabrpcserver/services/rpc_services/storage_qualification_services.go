// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package rpc_services

import (
	"context"

	"infra/cros/satlab/common/run"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
)

// parseDims parse the tags input.
func parseTags(data []*pb.Tag) map[string]string {
	tags := map[string]string{}
	for _, d := range data {
		tags[d.GetKey()] = d.GetValue()
	}

	return tags
}

// RunStorageQual run a storage qualification suite
func (s *SatlabRpcServiceServer) RunStorageQual(
	ctx context.Context,
	in *pb.RunStorageQualRequest,
) (*pb.RunStorageQualResponse, error) {
	if err := s.validateServices(); err != nil {
		return nil, err
	}

	r := &run.Run{
		Suite:     in.GetSuite(),
		Model:     in.GetModel(),
		Board:     in.GetBoard(),
		Milestone: in.GetMilestone(),
		Build:     in.GetBuild(),
		Pool:      in.GetPool(),
		AddedDims: parseDims(in.GetDims()),
		Tags:      parseTags(in.GetTags()),
		TRV2:      true,
	}
	buildLink, err := r.TriggerRun(ctx)
	if err != nil {
		return nil, err
	}

	return &pb.RunStorageQualResponse{BuildLink: buildLink}, nil
}
