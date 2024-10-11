// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package rpc_services

import (
	"context"
	"fmt"
	"infra/cros/satlab/common/run"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
)

// RunBvt run a bvt test with special parameters
func (s *SatlabRpcServiceServer) RunLabQual(
	ctx context.Context,
	in *pb.RunLabQualRequest,
) (*pb.RunLabQualResponse, error) {
	if err := s.validateServices(); err != nil {
		return nil, err
	}

	testArgs := fmt.Sprintf(`tast_expr=\(\"group:labqual_stable\"\) tast.firmware.firmwarePath=%s`, in.GetFirmwarePath())

	r := &run.Run{
		Tests:         []string{"tast.generic"},
		TestArgs:      testArgs,
		Model:         in.GetModel(),
		Board:         in.GetBoard(),
		Milestone:     in.GetMilestone(),
		Build:         in.GetBuild(),
		Pool:          in.GetPool(),
		AddedDims:     parseDims(in.GetDims()),
		Local:         true,
		CFT:           in.GetSettings().GetCft(),
		TRV2:          in.GetSettings().GetTrv2(),
		UploadToCpcon: in.GetSettings().GetUploadToCpcon(),
		Harness:       "tauto",
	}
	buildLink, err := r.TriggerRun(ctx)
	if err != nil {
		return nil, err
	}

	return &pb.RunLabQualResponse{BuildLink: buildLink}, nil
}
