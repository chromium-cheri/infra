// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"context"

	// "infra/libs/skylab/inventory"
	// "infra/libs/skylab/request"
	// "infra/libs/skylab/worker"
	"net/http"
	// "time"

	// "go.chromium.org/chromiumos/config/go/build/api"

	// "go.chromium.org/chromiumos/infra/proto/go/test_platform"
	// "go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/luci/auth"
	// "go.chromium.org/luci/buildbucket"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"

	// "go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/prpc"
	// "go.chromium.org/luci/lucictx"
	// "google.golang.org/grpc/metadata"
	// "google.golang.org/protobuf/types/known/timestamppb"
)

func NewBBClient(ctx context.Context) (buildbucketpb.BuildsClient, error) {
	hClient, err := HttpClient(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "create buildbucket client").Err()
	}
	pClient := &prpc.Client{
		C:    hClient,
		Host: "cr-buildbucket.appspot.com",
	}
	return buildbucketpb.NewBuildsPRPCClient(pClient), nil
}

func HttpClient(ctx context.Context) (*http.Client, error) {
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, auth.Options{
		Scopes: []string{auth.OAuthScopeEmail},
	})
	h, err := a.Client()
	if err != nil {
		return nil, errors.Annotate(err, "create http client").Err()
	}
	return h, nil
}
