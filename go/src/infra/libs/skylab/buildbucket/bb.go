// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package buildbucket provides a buildbucket Client with helper methods to schedule the tasks.
package buildbucket

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"google.golang.org/grpc"
	structbuilder "google.golang.org/protobuf/types/known/structpb"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"
)

// Set higher priority for admin task to compite with tests.
const defaultTaskPriority = 4

// ScheduleLabpackTaskParams includes the parameters necessary to schedule a labpack task.
type ScheduleLabpackTaskParams struct {
	UnitName         string
	ExpectedDUTState string
	Props            *structbuilder.Struct
	ExtraTags        []string
	// TODO(gregorynisbet): Support map[string]string as dims value.
	ExtraDims map[string]string
	// Bullder custom fields. If not provide default values will be used
	BuilderName    string
	BuilderProject string
	BuilderBucket  string
}

// Client provides helper methods to interact with buildbucket builds.
type Client interface {
	// ScheduleLabpackTask schedules a labpack task.
	// TODO(gregorynisbet): refactor this method to return a structured result.
	ScheduleLabpackTask(ctx context.Context, params *ScheduleLabpackTaskParams, clientName string) (string, int64, error)
	ScheduleBuild(ctx context.Context, bbReq *buildbucketpb.ScheduleBuildRequest, opts ...grpc.CallOption) (*buildbucketpb.Build, error)
}

// ClientImpl is the implementation of the Client interface.
type clientImpl struct {
	client buildbucketpb.BuildsClient
}

// NewClient returns a new client to interact with buildbucket builds.
func NewClient(ctx context.Context, hc *http.Client, options *prpc.Options) (Client, error) {
	if hc == nil {
		return nil, errors.Reason("buildbucket client cannot be created from nil http.Client").Err()
	}
	pClient := &prpc.Client{
		C:       hc,
		Host:    "cr-buildbucket.appspot.com",
		Options: options,
	}

	return &clientImpl{
		client: buildbucketpb.NewBuildsPRPCClient(pClient),
	}, nil
}

// NewHTTPClient returns an HTTP client with authentication set up.
func NewHTTPClient(ctx context.Context, f *authcli.Flags) (*http.Client, error) {
	o, err := f.Options()
	if err != nil {
		return nil, errors.Annotate(err, "failed to get auth options").Err()
	}
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, o)
	c, err := a.Client()
	if err != nil {
		return nil, errors.Annotate(err, "failed to create HTTP client").Err()
	}
	return c, nil
}

// ScheduleLabpackTask creates new task in build bucket with labpack.
//
// TODO (justinsuen): This is an unnecessary layer of API that should be
// deprecated.
func (c *clientImpl) ScheduleLabpackTask(ctx context.Context, params *ScheduleLabpackTaskParams, clientName string) (string, int64, error) {
	if params == nil {
		return "", 0, errors.Reason("ScheduleLabpackTask: params cannot be nil").Err()
	}
	dims := make(map[string]string)
	dims["dut_name"] = params.UnitName
	if params.ExpectedDUTState != "" {
		dims["dut_state"] = params.ExpectedDUTState
	}
	for key, value := range params.ExtraDims {
		if _, ok := dims[key]; !ok {
			dims[key] = value
		}
	}

	tags := []string{
		fmt.Sprintf("dut-name:%s", params.UnitName),
	}
	tags = append(tags, params.ExtraTags...)

	tagPairs, err := splitTagPairs(tags)
	if err != nil {
		return "", -1, err
	}
	b := &buildbucketpb.BuilderID{
		Project: "chromeos",
		Bucket:  "labpack_runner",
		Builder: "labpack_builder",
	}
	if params.BuilderName != "" {
		b.Builder = params.BuilderName
	}
	if params.BuilderProject != "" {
		b.Project = params.BuilderProject
	}
	if params.BuilderBucket != "" {
		b.Bucket = params.BuilderBucket
	}
	bbReq := &buildbucketpb.ScheduleBuildRequest{
		Builder:    b,
		Properties: params.Props,
		Tags:       tagPairs,
		Dimensions: bbDimensions(dims),
		Priority:   defaultTaskPriority,
	}

	build, err := c.client.ScheduleBuild(ctx, bbReq)
	if err != nil {
		return "", -1, err
	}
	url := fmt.Sprintf(BuildURLFmt, params.BuilderProject, params.BuilderBucket, params.BuilderName, build.Id)
	return url, build.Id, nil
}

// ScheduleBuild directly schedules a BuildBucket build.
func (c *clientImpl) ScheduleBuild(ctx context.Context, bbReq *buildbucketpb.ScheduleBuildRequest, opts ...grpc.CallOption) (*buildbucketpb.Build, error) {
	return c.client.ScheduleBuild(ctx, bbReq)
}

// BuildURLFmt is the format of a build URL.
const BuildURLFmt = "https://ci.chromium.org/p/%s/builders/%s/%s/b%d"

// splitTagPairs takes a list of tags and splits them into buildbucket
// key-values StringPairs.
func splitTagPairs(tags []string) ([]*buildbucketpb.StringPair, error) {
	ret := make([]*buildbucketpb.StringPair, 0, len(tags))
	for _, t := range tags {
		p := strings.SplitN(t, ":", 2)
		if len(p) != 2 {
			return nil, errors.Reason("malformed tag %s", t).Err()
		}
		ret = append(ret, &buildbucketpb.StringPair{
			Key:   strings.Trim(p[0], " "),
			Value: strings.Trim(p[1], " "),
		})
	}
	return ret, nil
}

// bbDimensions converts a map of dimensions to a slice of
// *buildbucketpb.RequestedDimension.
func bbDimensions(dims map[string]string) []*buildbucketpb.RequestedDimension {
	ret := make([]*buildbucketpb.RequestedDimension, len(dims))
	i := 0
	for key, value := range dims {
		ret[i] = &buildbucketpb.RequestedDimension{
			Key:   strings.Trim(key, " "),
			Value: strings.Trim(value, " "),
		}
		i++
	}
	return ret
}
