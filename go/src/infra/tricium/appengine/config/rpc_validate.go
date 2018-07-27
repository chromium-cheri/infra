// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/grpcutil"
	"golang.org/x/net/context"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common/config"
)

// ConfigServer represents the Tricium pRPC Config server.
type configServer struct{}

var server = &configServer{}

// Validate validates a project config.
func (*configServer) Validate(c context.Context, req *admin.ValidateRequest) (res *admin.ValidateResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(c, err)
	}()
	if req.ProjectConfig == nil {
		return nil, errors.Reason("missing project config").Tag(grpcutil.InvalidArgumentTag).Err()
	}
	sc := req.ServiceConfig
	if sc == nil {
		var err error
		if sc, err = config.LuciConfigServer.GetServiceConfig(c); err != nil {
			return nil, errors.Annotate(err, "failed to get service config").Tag(grpcutil.InvalidArgumentTag).Err()
		}
	}
	pc, err := config.Validate(sc, req.ProjectConfig)
	if err != nil {
		return nil, errors.Annotate(err, "failed to validate config").Tag(grpcutil.InternalTag).Err()
	}
	return &admin.ValidateResponse{ValidatedConfig: pc}, nil
}
