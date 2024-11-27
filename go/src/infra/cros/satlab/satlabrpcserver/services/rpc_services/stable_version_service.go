// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package rpc_services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"

	"infra/cros/recovery/models"
	"infra/cros/satlab/common/site"
	"infra/cros/servo/logging"
)

func (s *SatlabRpcServiceServer) GetStableVersion(ctx context.Context, in *pb.GetStableVersionRequest) (*pb.GetStableVersionResponse, error) {
	logging.Infof(ctx, "get stable version request")

	if err := s.validateServices(); err != nil {
		return nil, err
	}

	if in.GetBoard() == "" || in.GetModel() == "" {
		return nil, errors.New("invalid pramaters, missing board or model")
	}

	recoveryVersion := &models.RecoveryVersion{}
	fname := fmt.Sprintf("%s%s-%s.json", site.RecoveryVersionDirectory, in.GetBoard(), in.GetModel())
	// Check if the recovery file is exist
	if _, err := os.Stat(fname); err == nil {
		f, err := os.ReadFile(fname)

		// If we can't read the recovery file from the directory
		if err != nil {
			if recoveryVersion, err = s.buildService.FindMostStableBuildByBoardAndModel(ctx, in.GetBoard(), in.GetModel()); err != nil {
				return nil, err
			}
		}

		// If we decode json failed
		if err := json.Unmarshal([]byte(f), recoveryVersion); err != nil {
			if recoveryVersion, err = s.buildService.FindMostStableBuildByBoardAndModel(ctx, in.GetBoard(), in.GetModel()); err != nil {
				return nil, err
			}
		}
	} else {
		// handle file is not exist and other errors.
		if recoveryVersion, err = s.buildService.FindMostStableBuildByBoardAndModel(ctx, in.GetBoard(), in.GetModel()); err != nil {
			return nil, err
		}

	}

	return &pb.GetStableVersionResponse{
		OsImage:   recoveryVersion.GetOsImage(),
		FwImage:   recoveryVersion.GetFwImage(),
		FwVersion: recoveryVersion.GetFwVersion(),
	}, nil
}
