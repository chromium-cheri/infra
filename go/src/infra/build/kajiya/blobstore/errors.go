// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package blobstore

import (
	"fmt"

	"github.com/bazelbuild/remote-apis-sdks/go/pkg/digest"
	errpb "google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	// ErrMissingBlob is returned when a blob is not found in the CAS.
	ErrMissingBlob = MissingBlobs()
)

type MissingBlobsError struct {
	// Blobs is the set of missing blobs.
	Blobs []digest.Digest
}

func MissingBlobs(blobs ...digest.Digest) error {
	return &MissingBlobsError{blobs}
}

func (e *MissingBlobsError) Error() string {
	if len(e.Blobs) == 1 {
		return fmt.Sprintf("missing blob %s", e.Blobs[0])
	}
	return fmt.Sprintf("missing %d blobs", len(e.Blobs))
}

func (e *MissingBlobsError) Is(target error) bool {
	_, ok := target.(*MissingBlobsError)
	return ok
}

// GRPCStatus returns the list of missing blobs as a gRPC "FailedPrecondition" error
// as described in the Remote Execution API.
func (e *MissingBlobsError) GRPCStatus() *status.Status {
	violations := make([]*errpb.PreconditionFailure_Violation, 0, len(e.Blobs))
	for _, b := range e.Blobs {
		violations = append(violations, &errpb.PreconditionFailure_Violation{
			Type:    "MISSING",
			Subject: fmt.Sprintf("blobs/%s/%d", b.Hash, b.Size),
		})
	}

	s, err := status.New(codes.FailedPrecondition, "missing blobs").WithDetails(&errpb.PreconditionFailure{
		Violations: violations,
	})
	if err != nil {
		panic(fmt.Sprintf("failed to create status: %v", err))
	}

	return s
}
