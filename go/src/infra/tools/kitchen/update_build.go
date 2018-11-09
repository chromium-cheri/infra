// Copyright 2018 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"context"
	"sync"

	"github.com/golang/protobuf/proto"
	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/grpc/metadata"

	"go.chromium.org/luci/buildbucket"
	"go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/proto/milo"
	"go.chromium.org/luci/logdog/common/types"
	"go.chromium.org/luci/lucictx"
)

// runBuildUpdater calls client.UpdateBuild.
// Assumes requests are not mutated.
// Assumes references in the channel are unique.
// Assumes latest request overrides preceding ones.
// Exits when requests is closed or context is cancelled.
// Logs transient errors and returns a fatal error, if any.
func runBuildUpdater(ctx context.Context, client buildbucketpb.BuildsClient, buildToken string, requests <-chan *buildbucketpb.UpdateBuildRequest) error {
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs(buildbucket.BuildTokenHeader, buildToken))

	var latest *buildbucketpb.UpdateBuildRequest
	done := false
	cond := sync.NewCond(&sync.Mutex{})

	// Listen to new requests.
	go func() {
	loop:
		for {
			select {
			case r, ok := <-requests:
				if !ok {
					break loop
				}
				cond.L.Lock()
				latest = r
				cond.L.Unlock()
				cond.Signal()

			case <-ctx.Done():
				break loop
			}
		}

		cond.L.Lock()
		done = true
		cond.L.Unlock()
		cond.Signal()
	}()

	// Send requests.
	var sent *buildbucketpb.UpdateBuildRequest
	for {
		// Wait for news.
		cond.L.Lock()
		if sent == latest && !done {
			cond.Wait()
		}
		localLatest := latest
		localDone := done
		cond.L.Unlock()

		var err error
		if sent != localLatest {
			_, err = client.UpdateBuild(ctx, localLatest)
			if err != nil {
				logging.Errorf(ctx, "UpdateBuild RPC failed: %s", err)
			} else {
				sent = localLatest
			}

			// TODO(nodir): record tsmon metrics
		}

		if localDone {
			return err
		}
	}
}

// parseUpdateBuildRequest converts an annotation proto to an UpdateBuild RPC
// request.
// The returned request only attempts to update steps and output properties
// and asks no build fields in response.
// The context is used only for logging.
// annAddr is used to construct absolute logdog URLs of step logs.
func parseUpdateBuildRequest(c context.Context, buildID int64, ann *milo.Step, annAddr *types.StreamAddr) (*buildbucketpb.UpdateBuildRequest, error) {
	steps, err := buildbucket.ConvertBuildSteps(c, ann.Substep, annAddr)
	if err != nil {
		return nil, errors.Annotate(err, "failed to parse steps from an annotation proto").Err()
	}

	props, err := milo.ExtractProperties(ann)
	if err != nil {
		return nil, errors.Annotate(err, "failed to extract properties from an annotation proto").Err()
	}

	return &buildbucketpb.UpdateBuildRequest{
		Build: &buildbucketpb.Build{
			Id:    buildID,
			Steps: steps,
			Output: &buildbucketpb.Build_Output{
				Properties: props,
			},
		},
		UpdateMask: &field_mask.FieldMask{
			Paths: []string{
				"steps",
				"output.properties",
			},
		},
		// minimize output by asking nothing back.
		Fields: &field_mask.FieldMask{},
	}, nil
}

// readBuildSecrets populates c.buildSecrets from swarming secret bytes, if any.
func readBuildSecrets(ctx context.Context) (*buildbucketpb.BuildSecrets, error) {
	swarming := lucictx.GetSwarming(ctx)
	if swarming == nil {
		return nil, nil
	}

	secrets := &buildbucketpb.BuildSecrets{}
	if err := proto.Unmarshal(swarming.SecretBytes, secrets); err != nil {
		return nil, err
	}
	return secrets, nil
}

// buildUpdater implements an annotee callback for updated annotations
// and makes buildbucket.v2.Builds.UpdateBuild RPCs
// accordingly.
// It is mostly a stateful wrapper of the functions above.
type buildUpdater struct {
	ctx        context.Context
	annAddr    *types.StreamAddr
	client     buildbucketpb.BuildsClient
	buildID    int64
	buildToken string

	requests chan *buildbucketpb.UpdateBuildRequest
}

// AnnotationUpdated is a annotee.Options.AnnotationUpdated callback
// that enqueues an UpdateBuild RPC.
func (b *buildUpdater) AnnotationUpdated(annBytes []byte) {
	if err := b.annotationUpdated(annBytes); err != nil {
		logging.WithError(err).Errorf(b.ctx, "failed to enqueue UpdateBuild request")
		// TODO(nodir): record tsmon metrics
	}
}

// annotationUpdated implements AnnotationUpdated.
// Unmarshals milo.Proto, converts it to an UpdateBuild RPC
// request, and sends to b.requests.
// The request only attempts to update steps and output properties
// and asks no build fields in response.
func (b *buildUpdater) annotationUpdated(annBytes []byte) error {
	ann := &milo.Step{}
	if err := proto.Unmarshal(annBytes, ann); err != nil {
		return errors.Annotate(err, "failed to parse annotation proto").Err()
	}

	req, err := parseUpdateBuildRequest(b.ctx, b.buildID, ann, b.annAddr)
	if err != nil {
		return errors.Annotate(err, "failed to convert an annotation proto to an UpdateBuild RPC").Err()
	}

	b.requests <- req
	return nil
}

// Run continuously calls b.client.UpdateBuild based on annotation
// protos reported with AnnotationUpdated.
// Exits when ctx is cancelled.
// Logs transient errors and returns a fatal error, if any.
func (b *buildUpdater) Run() error {
	return runBuildUpdater(b.ctx, b.client, b.buildToken, b.requests)
}
