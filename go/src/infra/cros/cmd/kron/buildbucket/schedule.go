// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package buildbucket implements the interface required to schedule builder
// requests on the LUCI BuildBucket architecture.
package buildbucket

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/structpb"

	requestpb "go.chromium.org/chromiumos/infra/proto/go/test_platform"
	ctppb "go.chromium.org/chromiumos/infra/proto/go/test_platform/cros_test_platform"
	"go.chromium.org/luci/auth/client/authcli"
	bb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmdsupport/cmdlib"
	"infra/cros/cmd/kron/builds"
	"infra/cros/cmd/kron/common"
)

// buildBucketHost is the URL host for the BuildBucket API.
const buildBucketHost = "cr-buildbucket.appspot.com"

// Scheduler interface type describes the BB API functionality connection.
type Scheduler interface {
	Schedule(requests []*builds.EventWrapper, configName string) (*bb.Build, error)
	Schedule3d(request *builds.EventWrapper3d) (*bb.Build, error)
}

// client implements the Scheduler interface.
type client struct {
	ctx               context.Context
	buildBucketClient bb.BuildsClient
	isProd            bool
	dryRun            bool
}

// InitScheduler returns an operable Scheduler interface.
func InitScheduler(ctx context.Context, authOpts *authcli.Flags, isProd, dryRun bool) (Scheduler, error) {
	// Build the underlying HTTP client with the proper Auth Scoping.
	httpClient, err := cmdlib.NewHTTPClient(ctx, authOpts)
	if err != nil {
		return nil, err
	}

	// Form the custom prpc client that LUCI requires.
	prpcClient := &prpc.Client{
		C:    httpClient,
		Host: buildBucketHost,
	}

	return &client{
		ctx:               ctx,
		buildBucketClient: bb.NewBuildsClient(prpcClient),
		isProd:            isProd,
		dryRun:            dryRun,
	}, nil
}

// mergeRequests merge all CTP requests into one CTP recipe input properties object.
func mergeRequests(requests []*builds.EventWrapper) *ctppb.CrosTestPlatformProperties {
	ctpRequestInputProps := &ctppb.CrosTestPlatformProperties{
		Requests: map[string]*requestpb.Request{},
	}

	// Add all CTP Test Requests to the input properties struct mapped by their
	// unique request metadata.
	for _, request := range requests {
		addToCtpRequestInputProps(ctpRequestInputProps, request.CtpRequest, request.Event.ConfigName, request.Event.SuiteName)
	}

	return ctpRequestInputProps
}

// NewBBClient returns a bb client
func NewBBClient(authOpts *authcli.Flags) (bb.BuildsClient, error) {
	httpClient, err := cmdlib.NewHTTPClient(context.Background(), authOpts)
	if err != nil {
		return nil, fmt.Errorf("failed to create BuildBucket client: %w", err)
	}
	pClient := &prpc.Client{
		C:    httpClient,
		Host: buildBucketHost,
	}
	return bb.NewBuildsPRPCClient(pClient), nil
}

// generateBBRequest creates a BuildBucket Request proto with proper metadata in
// the tags.
func generateBBRequest(suiteName, configName string, dryRun bool, builder *bb.BuilderID, properties *structpb.Struct, requests []*builds.EventWrapper) (*bb.ScheduleBuildRequest, error) {
	// Generate the BuildBucket request.
	schedulerRequest := getScheduleRequest(suiteName, configName, dryRun, builder, properties)

	// Add all image, buildUuid, and eventUuid fields per test request.
	for _, request := range requests {
		image, err := getBuildImage(request.CtpRequest)
		if err != nil {
			return nil, err
		}

		appendTagToSchedulerRequest(schedulerRequest, "build-id", request.Event.BuildUuid)
		appendTagToSchedulerRequest(schedulerRequest, "event-id", request.Event.EventUuid)
		appendTagToSchedulerRequest(schedulerRequest, "label-image", image)
	}

	return schedulerRequest, nil

}

// ctpToBBRequest transforms the CTP request into a BuildBucket serviceable
// scheduling request.
func ctpToBBRequest(requests []*builds.EventWrapper, isProd, dryRun bool, configName string) (*bb.ScheduleBuildRequest, error) {
	// Create a struct of the CTP recipes properties with the single request
	// entry being passed in.
	ctpRequestInputProps := mergeRequests(requests)

	properties, err := generateProperties(ctpRequestInputProps)
	if err != nil {
		return nil, err
	}
	builder := getBuilder(isProd)
	// Since we combine requests of the same SuSch config, they will all share
	// the same suite value. Pull the first one for simplicity.
	suiteName := requests[0].CtpRequest.TestPlan.Suite[0].Name
	// Generate the BuildBucket request.
	schedulerRequest, err := generateBBRequest(suiteName, configName, dryRun, builder, properties, requests)
	if err != nil {
		return nil, err
	}

	return schedulerRequest, nil
}

// createCTPInputProperties merges all CTP requests in eventWrapper3d into one CTP recipe input properties object.
func createCTPInputProperties(eventWrapper3d *builds.EventWrapper3d) *ctppb.CrosTestPlatformProperties {
	if eventWrapper3d == nil || eventWrapper3d.CtpRequests == nil {
		common.Stdout.Printf("Empty request or has no ctp requests to process")
		return nil
	}
	ctpRequestInputProps := &ctppb.CrosTestPlatformProperties{
		Requests: map[string]*requestpb.Request{},
	}

	// Add all CTP Test Requests to the input properties struct mapped by their
	// unique request metadata.
	for _, request := range eventWrapper3d.CtpRequests {
		addToCtpRequestInputProps(ctpRequestInputProps, request, eventWrapper3d.Event.ConfigName, eventWrapper3d.Event.SuiteName)
	}
	return ctpRequestInputProps
}

// generateBBRequest3d creates a BuildBucket Request proto with proper metadata in
// the tags for 3d config.
func generateBBRequest3d(suiteName, configName string, dryRun bool, builder *bb.BuilderID, properties *structpb.Struct, eventWrapper3d *builds.EventWrapper3d) (*bb.ScheduleBuildRequest, error) {
	// Generate the BuildBucket request.
	schedulerRequest := getScheduleRequest(suiteName, configName, dryRun, builder, properties)

	// Add all image, buildUuid, and eventUuid fields per test request.
	for _, request := range eventWrapper3d.CtpRequests {
		image, err := getBuildImage(request)
		if err != nil {
			return nil, err
		}
		appendTagToSchedulerRequest(schedulerRequest, "label-image", image)
	}
	appendTagToSchedulerRequest(schedulerRequest, "release-build-id", eventWrapper3d.Event.BuildUuid)
	appendTagToSchedulerRequest(schedulerRequest, "event-id", eventWrapper3d.Event.EventUuid)

	return schedulerRequest, nil

}

// eventWrapper3dToBBRequest transforms the CTP requests in eventWrapper3d into a BuildBucket serviceable
// scheduling request.
func eventWrapper3dToBBRequest(eventWrapper3d *builds.EventWrapper3d, isProd, dryRun bool) (*bb.ScheduleBuildRequest, error) {
	// Create a struct of the CTP recipes properties with the single request
	// entry being passed in.
	ctpRequestInputProps := createCTPInputProperties(eventWrapper3d)
	if ctpRequestInputProps == nil {
		return nil, nil
	}

	properties, err := generateProperties(ctpRequestInputProps)
	if err != nil {
		return nil, err
	}
	builder := getBuilder(isProd)

	// All share the same suite value so any works.
	suiteName := eventWrapper3d.CtpRequests[0].TestPlan.Suite[0].Name

	// Generate the BuildBucket request.
	schedulerRequest, err := generateBBRequest3d(suiteName, eventWrapper3d.Event.ConfigName, dryRun, builder, properties, eventWrapper3d)
	if err != nil {
		return nil, err
	}

	return schedulerRequest, nil
}

// Schedule takes in a batch of EventWrappers and schedules it via the BuildBucket API.
func (c *client) Schedule(requests []*builds.EventWrapper, configName string) (*bb.Build, error) {
	schedulerRequest, err := ctpToBBRequest(requests, c.isProd, c.dryRun, configName)
	if err != nil {
		return nil, err
	}

	build, err := c.buildBucketClient.ScheduleBuild(c.ctx, schedulerRequest)
	if err != nil {
		return nil, err
	}

	return build, nil
}

// Schedule3d takes in one eventWrapper3d and schedules it via the BuildBucket API.
func (c *client) Schedule3d(request *builds.EventWrapper3d) (*bb.Build, error) {
	schedulerRequest, err := eventWrapper3dToBBRequest(request, c.isProd, c.dryRun)
	if err != nil {
		return nil, err
	}

	build, err := c.buildBucketClient.ScheduleBuild(c.ctx, schedulerRequest)
	if err != nil {
		return nil, err
	}

	return build, nil
}
