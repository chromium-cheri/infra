// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package rpc

import (
	"context"

	"go.chromium.org/luci/server/auth"

	"infra/appengine/weetbix/internal/config"
	pb "infra/appengine/weetbix/proto/v1"
)

// A server that provides the data to initialize the client.
type initDataServer struct{}

// Gets the initialization data.
func (*initDataServer) Get(ctx context.Context, request *pb.GetInitDataRequest) (*pb.InitDataDetails, error) {
	logoutURL, err := auth.LogoutURL(ctx, request.ReferrerUrl)
	if err != nil {
		return nil, err
	}

	config, err := config.Get(ctx)
	if err != nil {
		return nil, err
	}

	return &pb.InitDataDetails{
		HostsUrls: &pb.HostsUrls{
			MonorailHostUrl: config.MonorailHostname,
		},
		User: &pb.User{
			Email: auth.CurrentUser(ctx).Email,
		},
		AuthUrls: &pb.AuthUrls{
			LogoutUrl: logoutURL,
		},
	}, nil
}

// Creates a new initialization data server.
func NewInitDataServer() *pb.DecoratedInitData {
	return &pb.DecoratedInitData{
		Prelude:  checkAllowedPrelude,
		Service:  &initDataServer{},
		Postlude: gRPCifyAndLogPostlude,
	}
}
