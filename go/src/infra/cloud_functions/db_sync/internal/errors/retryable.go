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
	"sync"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Retryable returns whether or not the given error is retryable.
//
// By default, the following status codes are retryable:
// - Aborted
// - DeadlineExceeded
// - FailedPrecondition
// - Internal          (400)
// - OutofRange
// - ResourceExhausted
// - Unavailable       (429, 502, 503, 504)
//
// By defaultm the following errors are non-retryable:
// - AlreadyExists
// - Canceled
// - InvalidArgument
// - NotFound
// - OK               (<400)
// - PermissionDenied (403)
// - Unauthenticated  (401)
// - Unimplemented    (404)
// - Unknown
//
// Nil errors, or errors with a status code of OK are considered non-retryable.
func Retryable(err error) bool {
	r.RLock()
	defer r.RUnlock()

	return retryableCodes[status.Code(From(err))]
}

// SetRetryable sets the given codes to be considered retryable.
// See the function comment for `Retryable` for default retryable and
// non-retryable codes.
func SetRetryable(c ...codes.Code) {
	r.Lock()
	defer r.Unlock()

	for _, d := range c {
		retryableCodes[d] = true
	}
}

// SetNonRetryable sets the given codes to be considered non-retryable.
// See the function comment for `Retryable` for default retryable and
// non-retryable codes.
func SetNonRetryable(c ...codes.Code) {
	r.Lock()
	defer r.Unlock()

	for _, d := range c {
		retryableCodes[d] = false
	}
}

var (
	r              sync.RWMutex
	retryableCodes = map[codes.Code]bool{
		// Retryable codes.
		codes.Aborted:            true,
		codes.DeadlineExceeded:   true,
		codes.FailedPrecondition: true,
		codes.Internal:           true,
		codes.OutOfRange:         true,
		codes.ResourceExhausted:  true,
		codes.Unavailable:        true,

		// Non-retryable codes.
		codes.AlreadyExists:    false,
		codes.Canceled:         false,
		codes.InvalidArgument:  false,
		codes.NotFound:         false,
		codes.OK:               false,
		codes.PermissionDenied: false,
		codes.Unauthenticated:  false,
		codes.Unimplemented:    false,
		codes.Unknown:          false,
	}
)
