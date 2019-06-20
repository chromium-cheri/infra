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

package sql

import (
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestImportRequestValidate(t *testing.T) {
	tests := []struct {
		name string
		req  ImportRequest
		want codes.Code
	}{{
		"Valid import request",
		ImportRequest{
			Bucket:   "gs://foo",
			Database: "foo",
			Filename: "export.sql.gz",
			Instance: "master",
			Project:  "bar-baz",
		},
		codes.OK,
	}, {
		"Invalid import request - Required field(s) not specified",
		ImportRequest{},
		codes.InvalidArgument,
	}, {
		"Invalid import request - GCS bucket incorrect",
		ImportRequest{
			Bucket:   "foo",
			Database: "foo",
			Filename: "export.sql.gz",
			Instance: "master",
			Project:  "bar-baz",
		},
		codes.InvalidArgument,
	}}

	for _, tc := range tests {
		if got := status.Code(tc.req.Validate()); got != tc.want {
			t.Errorf("%s: ImportRequest{...}.Validate() = %v; want %v", tc.name, got, tc.want)
		}
	}
}
