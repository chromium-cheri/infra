// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package bb provides a buildbucket Client with helper methods for interacting
// with builds.
package bb

import (
	"context"
	"fmt"

	"go.chromium.org/luci/auth"
	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"infra/chromium/compilator_watcher/internal/site"
)

const FakeBBClientContextKey = "Key for fake bb client"

type BuildsClient interface {
	GetBuild(ctx context.Context, ID int64) (*buildbucket_pb.Build, error)
}

// Client provides helper methods to interact with buildbucket builds.
type Client struct {
	client buildbucket_pb.BuildsClient
}

// getBuildFields is the list of buildbucket fields that are needed.
// See go/buildbucket-proto for the list of all fields.
var getBuildFields = []string{
	"id",
	// Build details are parsed from the build's properties.
	"output.properties",
	// Build status is used to determine whether the build is complete.
	"status",
	"steps",
	"summary_markdown",
	"start_time",
	"end_time",
}

// GetBuild gets a buildbucket build by ID.
func (c *Client) GetBuild(ctx context.Context, ID int64) (*buildbucket_pb.Build, error) {
	req := &buildbucket_pb.GetBuildRequest{
		Id:     ID,
		Fields: &fieldmaskpb.FieldMask{Paths: getBuildFields},
	}
	build, err := c.client.GetBuild(ctx, req)
	if err != nil {
		return nil, errors.Annotate(err, "get build").Err()
	}
	return build, nil
}

type FakeBuildClient struct{callCount int}

func (c *FakeBuildClient) GetBuild(ctx context.Context, ID int64) (*buildbucket_pb.Build, error) {
	fmt.Println("fakeBuildClient getBUild")
	if fakeBuilds := ctx.Value(FakeBBClientContextKey).([]*buildbucket_pb.Build); fakeBuilds != nil {
		fmt.Println(fakeBuilds)
		fmt.Println(c.callCount)
		if c.callCount >= len(fakeBuilds) {
			return fakeBuilds[len(fakeBuilds) - 1], nil
		}
		build := fakeBuilds[c.callCount]
		c.callCount += 1
		return build, nil
	}
	return nil, nil
}

// NewClient returns a new client to interact with buildbucket builds from the given builder.
func NewClient(ctx context.Context) (BuildsClient, error) {
	if bbclient := ctx.Value(FakeBBClientContextKey); bbclient != nil {
		return &FakeBuildClient{callCount: 0}, nil
	}
	httpClient, err := auth.NewAuthenticator(ctx, auth.SilentLogin, auth.Options{}).Client()
	if err != nil {
		return nil, err
	}

	pClient := &prpc.Client{
		C:       httpClient,
		Host:    "cr-buildbucket.appspot.com",
		Options: site.DefaultPRPCOptions,
	}

	return &Client{
		client: buildbucket_pb.NewBuildsPRPCClient(pClient),
	}, nil
}
