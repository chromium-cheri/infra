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

func TestExportRequestValidate(t *testing.T) {
	tests := []struct {
		name string
		req  ExportRequest
		want codes.Code
	}{{
		"Valid export request",
		ExportRequest{
			Bucket:    "gs://foo",
			Filename:  "export.sql.gz",
			Instance:  "replica1",
			Project:   "foo-bar",
			Databases: []string{"foo"},
			Tables:    []string{"baz"},
		},
		codes.OK,
	}, {
		"Invalid export request - Required field(s) not specified",
		ExportRequest{
			ExportFromMaster: true,
			Databases:        []string{"foo"},
			MasterData:       true,
			SchemaOnly:       true,
			Tables:           []string{"baz"},
		},
		codes.InvalidArgument,
	}, {
		"Invalid export request - GCS bucket incorrect",
		ExportRequest{
			Bucket:   "foo",
			Filename: "export.sql.gz",
			Instance: "replica1",
			Project:  "foo-bar",
		},
		codes.InvalidArgument,
	}, {
		"Invalid export request - Multiple databases and tables specified",
		ExportRequest{
			Bucket:    "gs://foo",
			Filename:  "export.sql.gz",
			Instance:  "replica1",
			Project:   "foo-bar",
			Databases: []string{"foo", "bar"},
			Tables:    []string{"baz"},
		},
		codes.InvalidArgument,
	}}

	for _, tc := range tests {
		if got := status.Code(tc.req.Validate()); got != tc.want {
			t.Errorf("%s: ExportRequest{...}.Validate() = %v; want %v", tc.name, got, tc.want)
		}
	}
}
