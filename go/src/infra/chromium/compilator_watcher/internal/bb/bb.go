// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package bb provides a buildbucket Client with helper methods for interacting
// with builds.
package bb

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"time"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	structpb "github.com/golang/protobuf/ptypes/struct"
	"go.chromium.org/luci/auth"
	buildbucket_pb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/genproto/protobuf/field_mask"
	structbuilder "google.golang.org/protobuf/types/known/structpb"
	"infra/chromium/compilator_watcher/internal/site"
)

// Client provides helper methods to interact with buildbucket builds.
type Client struct {
	client    buildbucket_pb.BuildsClient
}

// GetBuild gets a buildbucket build by ID.
func (c *Client) GetBuild(ctx context.Context, ID int64) (*Build, error) {
	req := &buildbucket_pb.GetBuildRequest{
		Id:     ID,
		Fields: &field_mask.FieldMask{Paths: getBuildFields},
	}
	build, err := c.client.GetBuild(ctx, req)
	if err != nil {
		return nil, errors.Annotate(err, "get build").Err()
	}
	return build, nil
}

// NewClient returns a new client to interact with buildbucket builds from the given builder.
func NewClient(ctx context.Context) (*Client, error) {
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
		client:    buildbucket_pb.NewBuildsPRPCClient(pClient),
	}, nil
}

