// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package services

import (
	"context"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/grpc/prpc"
	resultdbpb "go.chromium.org/luci/resultdb/proto/v1"

	"go.chromium.org/infra/cros/satlab/common/site"
)

func NewResultDBClient(ctx context.Context) (resultdbpb.ResultDBClient, error) {
	opts := site.GetAuthOption(ctx)
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, opts)
	c, err := a.Client()
	if err != nil {
		return nil, err
	}
	rdbClient := resultdbpb.NewResultDBPRPCClient(&prpc.Client{
		C:       c,
		Host:    site.ProdRDBService,
		Options: prpc.DefaultOptions(),
	})
	return rdbClient, nil
}
