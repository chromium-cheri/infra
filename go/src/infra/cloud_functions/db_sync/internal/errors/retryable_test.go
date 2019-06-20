// Copyright 2019 The Chromium Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package errors

import (
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRetryable(t *testing.T) {
	errors := []error{
		status.Error(codes.Aborted, "aborted"),
		status.Error(codes.DeadlineExceeded, "deadline exceeded"),
		status.Error(codes.FailedPrecondition, "failed precondition"),
		status.Error(codes.Internal, "internal"),
		status.Error(codes.OutOfRange, "out of range"),
		status.Error(codes.ResourceExhausted, "resource exhausted"),
		status.Error(codes.Unavailable, "unavailable"),
	}

	for _, err := range errors {
		if !Retryable(err) {
			t.Errorf("Retryable(%#v) = false; want true", err)
		}
	}
}

func TestNonRetryable(t *testing.T) {
	errors := []error{
		nil,
		status.Error(codes.AlreadyExists, "already exists"),
		status.Error(codes.Canceled, "canceled"),
		status.Error(codes.InvalidArgument, "invalid argument"),
		status.Error(codes.NotFound, "not found"),
		status.Error(codes.OK, "ok"),
		status.Error(codes.PermissionDenied, "permission denied"),
		status.Error(codes.Unauthenticated, "unauthenticated"),
		status.Error(codes.Unimplemented, "unimplemented"),
		status.Error(codes.Unknown, "unknown"),
	}

	for _, err := range errors {
		if Retryable(err) {
			t.Errorf("Retryable(%#v) = true; want false", err)
		}
	}
}
