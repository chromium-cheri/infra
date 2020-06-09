// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package bb implements a BuildBucket.Client using calls to BuildBucket.
package bb

import (
	"context"
	"net/http"
	"strings"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/genproto/protobuf/field_mask"

	pb "go.chromium.org/luci/buildbucket/proto"

	"infra/cros/cmd/result_flow/internal/site"
)

// Client represents resultFlowBBClient to interact with Buildbucket.
type Client interface {
	GetTargetBuilds(bIDs []int64) ([]*pb.Build, error)
}

type resultFlowBBClient struct {
	ctx           context.Context
	b             pb.BuildsClient
	requestFields []string
}

// NewResultFlowBBClients creates a new Client to interact with BuildBucket.
func NewResultFlowBBClients(ctx context.Context, conf site.BuildbucketConfig, fields []string, authOpts auth.Options) (Client, error) {
	hClient, err := httpClient(ctx, authOpts)
	if err != nil {
		return nil, errors.Annotate(err, "create buildbucket client").Err()
	}

	b := pb.NewBuildsPRPCClient(&prpc.Client{
		C:    hClient,
		Host: conf.Host,
	})

	return &resultFlowBBClient{ctx, b, fields}, nil
}

func httpClient(ctx context.Context, authOpts auth.Options) (*http.Client, error) {
	httpClient, err := auth.NewAuthenticator(ctx, auth.InteractiveLogin, authOpts).Client()
	if err != nil {
		return nil, errors.Annotate(err, "failed to create http client").Err()
	}
	return httpClient, nil
}

// GetTargetBuilds gets the pb.Build object from BuildBucket API via a batch request.
func (c *resultFlowBBClient) GetTargetBuilds(bIDs []int64) ([]*pb.Build, error) {
	if len(bIDs) == 0 {
		return []*pb.Build{}, nil
	}
	br, err := c.b.Batch(c.ctx, batchRequest(c.requestFields, bIDs))
	if err != nil {
		return nil, errors.Annotate(err, "failed to fetch build %s", strings.Join(toString(bIDs), ",")).Err()
	}
	var builds []*pb.Build
	for _, r := range br.Responses {
		if _, ok := r.Response.(*pb.BatchResponse_Response_Error); ok {
			logging.Errorf(c.ctx, "Failed to catch build, err: %v", r)
			continue
		}
		res := r.Response.(*pb.BatchResponse_Response_GetBuild)
		builds = append(builds, res.GetBuild)
	}
	return builds, nil
}

func batchRequest(f []string, bIDs []int64) *pb.BatchRequest {
	var r []*pb.BatchRequest_Request
	for _, bID := range bIDs {
		r = append(r, &pb.BatchRequest_Request{
			Request: &pb.BatchRequest_Request_GetBuild{
				GetBuild: &pb.GetBuildRequest{
					Id:     bID,
					Fields: &field_mask.FieldMask{Paths: f},
				},
			},
		})
	}
	return &pb.BatchRequest{Requests: r}
}

func toString(bIDs []int64) []string {
	var s []string
	for bID := range bIDs {
		s = append(s, string(bID))
	}
	return s
}
