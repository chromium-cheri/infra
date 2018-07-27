// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"golang.org/x/net/context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/grpcutil"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common/config"
)

func (*configServer) GenerateWorkflow(c context.Context, req *admin.GenerateWorkflowRequest) (res *admin.GenerateWorkflowResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(c, err)
	}()
	if req.Project == "" {
		return nil, errors.Reason("missing project name").Tag(grpcutil.InvalidArgumentTag).Err()
	}
	pc, err := config.LuciConfigServer.GetProjectConfig(c, req.Project)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get project config").Tag(grpcutil.InvalidArgumentTag).Err()
	}
	sc, err := config.LuciConfigServer.GetServiceConfig(c)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get service config").Tag(grpcutil.InvalidArgumentTag).Err()
	}
	wf, err := config.Generate(sc, pc, req.Files)
	if err != nil {
		return nil, errors.Annotate(err, "failed to validate config").Tag(grpcutil.InternalTag).Err()
	}
	return &admin.GenerateWorkflowResponse{Workflow: wf}, nil
}
