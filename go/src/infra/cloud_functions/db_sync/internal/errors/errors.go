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
	"google.golang.org/api/googleapi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// From returns a new error with an appropriate status code, preserving its
// message:
//  - Nil errors will return nil.
//  - Errors which already have a status code will return an unmodified error.
//  - Errors with an underlying type of *googleapi.Error, a status code will be
//    derived by the `CodeFromHTTP` function.
//  - All other errors will be returned with the status code of Unknown.
func From(err error) error {
	if err == nil {
		return nil
	}

	if _, ok := status.FromError(err); ok {
		return err
	}

	if e, ok := err.(*googleapi.Error); ok {
		return status.Error(CodeFromHTTP(e.Code), err.Error())
	}

	return status.Error(codes.Unknown, err.Error())
}
