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

// buildUpdater implements an annotee callback for updated annotations
// and makes buildbucket.v2.Builds.UpdateBuild RPCs accordingly.
type buildUpdater struct {
	annAddr    *types.StreamAddr
	buildID    int64
	buildToken string
	client     buildbucketpb.BuildsClient

	// annotations contains latest state of the proto in the form of
	// binary serialized milo.Step.
	// Must not be closed, cancel ctx instead.
	annotations chan []byte
}

// run calls client.UpdateBuild on new annotations.
// Logs transient errors and returns a fatal error, if any.
func (b *buildUpdater) Run(ctx context.Context) error {
	ctx = metadata.NewOutgoingContext(ctx, metadata.Pairs(buildbucket.BuildTokenHeader, b.buildToken))

	var latest []byte
	latestVer := 0
	done := false
	cond := sync.NewCond(&sync.Mutex{})

	// Listen to new requests.
	go func() {
		for {
			select {
			case ann := <-b.annotations:
				cond.L.Lock()
				latest = ann
				latestVer++
				cond.L.Unlock()
				cond.Signal()

			case <-ctx.Done():
				cond.L.Lock()
				done = true
				cond.L.Unlock()
				cond.Signal()
				return
			}
		}
	}()

	// Send requests.
	var sentVer int
	for {
		// Wait for news.
		cond.L.Lock()
		if sentVer == latestVer && !done {
			cond.Wait()
		}
		localLatest := latest
		localLatestVer := latestVer
		localDone := done
		cond.L.Unlock()

		var err error
		if sentVer != localLatestVer {
			if err = b.updateBuild(ctx, localLatest); err != nil {
				logging.Errorf(ctx, "UpdateBuild RPC failed: %s", err)
			} else {
				sentVer = localLatestVer
			}
		}

		if localDone {
			return err
		}
	}
}

func (b *buildUpdater) updateBuild(ctx context.Context, annBytes []byte) error {
	req, err := b.parseRequest(ctx, annBytes)
	if err != nil {
		return errors.Annotate(err, "failed to parse UpdateBuild request").Err()
	}

	if _, err = b.client.UpdateBuild(ctx, req); err != nil {
		return errors.Annotate(err, "UpdateBuild RPC failed").Err()
	}

	return nil
}

// parseRequest converts a binary-serialized annotation proto to an UpdateBuild
// RPC request.
// The returned request only attempts to update steps and output properties
// and asks no build fields in response.
func (b *buildUpdater) parseRequest(ctx context.Context, annBytes []byte) (*buildbucketpb.UpdateBuildRequest, error) {
	ann := &milo.Step{}
	if err := proto.Unmarshal(annBytes, ann); err != nil {
		return nil, errors.Annotate(err, "failed to parse annotation proto").Err()
	}

	steps, err := buildbucket.ConvertBuildSteps(ctx, ann.Substep, b.annAddr)
	if err != nil {
		return nil, errors.Annotate(err, "failed to parse steps from an annotation proto").Err()
	}

	props, err := milo.ExtractProperties(ann)
	if err != nil {
		return nil, errors.Annotate(err, "failed to extract properties from an annotation proto").Err()
	}

	return &buildbucketpb.UpdateBuildRequest{
		Build: &buildbucketpb.Build{
			Id:    b.buildID,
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

// AnnotationUpdated is a annotee.Options.AnnotationUpdated callback
// that enqueues an UpdateBuild RPC.
// Assumes annBytes will stay unchanged.
func (b *buildUpdater) AnnotationUpdated(annBytes []byte) {
	b.annotations <- annBytes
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
