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

// MissingBlobsError is an error type that indicates that one or more blobs are
// missing from the blob store. This is used to indicate that a client needs to
// upload the missing blobs before the operation can proceed.
type MissingBlobsError struct {
	// Blobs is the list of missing blobs.
	Blobs []digest.Digest
}

// Error implements the error interface for MissingBlobsError so that it can be
// used as an error value.
func (e MissingBlobsError) Error() string {
	if len(e.Blobs) == 1 {
		return fmt.Sprintf("missing blob %s", e.Blobs[0])
	}
	return fmt.Sprintf("missing %d blobs", len(e.Blobs))
}

// GRPCStatus implements an interface used by gRPC's status package to convert
// an error into a gRPC status. This is used to return a gRPC status from a
// gRPC service method. In this case, we return the list of missing blobs as a
// "FailedPrecondition" error as described in the Remote Execution API.
func (e MissingBlobsError) GRPCStatus() *status.Status {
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
