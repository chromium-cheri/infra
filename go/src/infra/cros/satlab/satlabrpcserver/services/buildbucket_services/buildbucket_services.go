// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package buildbucket provides a Buildbucket client with helper methods for
// interacting with builds.
package buildbucket_services

import (
	"context"
	"fmt"
	"strings"

	"infra/cros/satlab/common/site"

	"go.chromium.org/luci/auth"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/prpc"
	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/grpc"
)

// BuildsClient is a subset of buildbucketpb.BuildsClient providing a smaller surface area for unit tests
type BuildsClient interface {
	GetBuild(context.Context, *buildbucketpb.GetBuildRequest, ...grpc.CallOption) (*buildbucketpb.Build, error)
	SearchBuilds(ctx context.Context, in *buildbucketpb.SearchBuildsRequest, opts ...grpc.CallOption) (*buildbucketpb.SearchBuildsResponse, error)
}

// Client provides helper methods to interact with Buildbucket builds.
type Client interface {
	GetBuildsClient() BuildsClient
	GetBuilderID() *buildbucketpb.BuilderID
	GetAllBuildsWithTags(ctx context.Context, tags map[string]string, searchBuildsRequest *buildbucketpb.SearchBuildsRequest) ([]*buildbucketpb.Build, error)
	GetBuild(ctx context.Context, ID int64, fields ...string) (*buildbucketpb.Build, error)
	BuildURL(ID int64) string
}

type client struct {
	client    BuildsClient
	builderID *buildbucketpb.BuilderID
}

// NewClient returns a new client to interact with Buildbucket builds from the
// given builder.
func NewClient(ctx context.Context, builder *buildbucketpb.BuilderID) (Client, error) {

	options := site.GetAuthOption(ctx)
	fmt.Printf("options:%v", options)
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, options)
	httpClient, err := a.Client()
	if err != nil {
		fmt.Printf("Auth err:%v", err)
		// logging.Errorf(ctx, "Failed to create a buildbucket httpClient %v\n", err)
		return nil, err
	}

	prpcClient := &prpc.Client{
		C:    httpClient,
		Host: site.BuildBucketeHost,
	}
	fmt.Printf("prpcClient")
	return &client{
		client:    buildbucketpb.NewBuildsPRPCClient(prpcClient),
		builderID: builder,
	}, nil
}

// GetBuildsClient returns a builds client associated with the Client.
func (c *client) GetBuildsClient() BuildsClient {
	return c.client
}

// GetBuilderId returns a builder ID associated with the Client.
func (c *client) GetBuilderID() *buildbucketpb.BuilderID {
	return c.builderID
}

// NewClientForTesting returns a new client with only the builderID configured.
func NewClientForTesting(builder *buildbucketpb.BuilderID) Client {
	return &client{builderID: builder}
}

// getAllBuilds performs a SearchBuilds call with the given SearchBuildsRequest,
// and returns all the builds that were found. For searches that return many
// builds, this function avoids having to deal with search pagination logic.
// This function only searches builds from the Client's builder.
func (c *client) getAllBuilds(ctx context.Context, searchBuildsRequest *buildbucketpb.SearchBuildsRequest) ([]*buildbucketpb.Build, error) {
	// The Client is only designed to interact with builds from its builderID,
	// so we set that builderID within this function to keep the caller's
	// request simple.

	logging.Infof(ctx, "searchBuildsRequest %v", searchBuildsRequest)
	searchBuildsRequest.Predicate.Builder = c.builderID
	logging.Infof(ctx, "c.builderID %v", c.builderID)
	// Reset the PageToken to ensure we start at the beginning of the results.
	searchBuildsRequest.PageToken = ""

	var allBuilds []*buildbucketpb.Build
	for {
		response, err := c.client.SearchBuilds(ctx, searchBuildsRequest)
		if err != nil {
			return nil, err
		}
		allBuilds = append(allBuilds, response.Builds...)
		if response.NextPageToken == "" {
			break
		}
		searchBuildsRequest.PageToken = response.NextPageToken
	}
	return allBuilds, nil
}

// GetAllBuildsWithTags returns all builds with the given tags matching the
// given SearchBuildsRequest. (Technically, the SearchBuildsRequest could
// include tags in the form []*buildbucketpb.StringPair; this function simply
// allows passing tags in the simpler map[string]string form.)
func (c *client) GetAllBuildsWithTags(ctx context.Context, tags map[string]string, searchBuildsRequest *buildbucketpb.SearchBuildsRequest) ([]*buildbucketpb.Build, error) {
	// Convert tags to []*buildbucketpb.StringPair and add to search request.
	searchPredicate := searchBuildsRequest.Predicate
	if searchPredicate == nil {
		searchPredicate = &buildbucketpb.BuildPredicate{}
	}
	searchPredicate.Tags = bbTags(tags)
	logging.Infof(ctx, "searchPredicate.Tags %v", searchPredicate.Tags)

	return c.getAllBuilds(ctx, searchBuildsRequest)
}

// GetBuild gets a Buildbucket build by ID, with the given build fields
// populated. If no fields are given, all fields will be populated.
func (c *client) GetBuild(ctx context.Context, ID int64, fields ...string) (*buildbucketpb.Build, error) {
	if len(fields) == 0 {
		fields = []string{"*"}
	}
	request := &buildbucketpb.GetBuildRequest{
		Id:     ID,
		Fields: &field_mask.FieldMask{Paths: fields},
	}
	build, err := c.client.GetBuild(ctx, request)
	if err != nil {
		return nil, errors.Annotate(err, "get build").Err()
	}
	return build, nil
}

// BuildURL constructs the URL for the LUCI page of the build (of the client's
// builder) with the given ID.
func (c *client) BuildURL(ID int64) string {
	return fmt.Sprintf(
		"https://ci.chromium.org/ui/p/%s/builders/%s/%s/b%d",
		c.builderID.Project, c.builderID.Bucket, c.builderID.Builder, ID)
}

// bbDims converts the given map[string]string of bot dimensions to the
// required []*buildbucketpb.RequestedDimension type for Buildbucket requests.
func bbDims(dims map[string]string) []*buildbucketpb.RequestedDimension {
	var bbDimList []*buildbucketpb.RequestedDimension
	for key, val := range dims {
		bbDimList = append(bbDimList, &buildbucketpb.RequestedDimension{
			Key:   strings.Trim(key, " "),
			Value: strings.Trim(val, " "),
		})
	}
	return bbDimList
}

// bbTags converts the given map[string]string of Buildbucket tags to the
// required []*buildbucketpb.StringPair type for Buildbucket requests.
func bbTags(tags map[string]string) []*buildbucketpb.StringPair {
	var bbTagList []*buildbucketpb.StringPair
	for key, val := range tags {
		bbTagList = append(bbTagList, &buildbucketpb.StringPair{
			Key:   strings.Trim(key, " "),
			Value: strings.Trim(val, " "),
		})
	}
	return bbTagList
}

// FindDimValInRequestedDims finds the given dimension value in the build's
// requested dimensions, which are of type []*buildbucketpb.RequestedDimension.
//
// Since the dimensions looped through are not of type
// []*buildbucketpb.StringPair, some duplicate code is unfortunately required.
func FindDimValInRequestedDims(dim string, build *buildbucketpb.Build) string {
	requestedDims := build.GetInfra().GetBuildbucket().GetRequestedDimensions()
	for _, d := range requestedDims {
		if d.GetKey() == dim {
			return d.GetValue()
		}
	}
	return ""
}

// FindDimValInFinalDims finds the given dimension value in the build's
// requested dimensions.
func FindDimValInFinalDims(dim string, build *buildbucketpb.Build) string {
	provisionedDims := build.GetInfra().GetSwarming().GetBotDimensions()
	return findKeyValInStringPairs(dim, provisionedDims)
}

// FindTagVal finds the given tag value in the build's tags.
func FindTagVal(tag string, build *buildbucketpb.Build) string {
	return findKeyValInStringPairs(tag, build.Tags)
}

// findKeyValInStringPairs finds the given key's value in the given StringPairs.
func findKeyValInStringPairs(key string, pairs []*buildbucketpb.StringPair) string {
	for _, p := range pairs {
		if p.GetKey() == key {
			return p.GetValue()
		}
	}
	return ""
}

// idMatch returns true if the given ID to match is found in the given ID list.
func idMatch(idToMatch string, idList []string) bool {
	for _, id := range idList {
		if idToMatch == id {
			return true
		}
	}
	return false
}

// containsStep returns true if a step with the given name is found in the
// given slice of steps.
func containsStep(steps []*buildbucketpb.Step, stepName string) bool {
	for _, step := range steps {
		if step.Name == stepName {
			return true
		}
	}
	return false
}
