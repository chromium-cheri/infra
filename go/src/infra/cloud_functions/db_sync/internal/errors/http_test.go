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
)

func TestCodeFromHTTP(t *testing.T) {
	tests := []struct {
		status int
		want   codes.Code
	}{
		{200, codes.OK},
		{399, codes.OK},
		{400, codes.Internal},
		{401, codes.Unauthenticated},
		{402, codes.Unknown},
		{403, codes.PermissionDenied},
		{404, codes.Unimplemented},
		{409, codes.AlreadyExists},
		{429, codes.Unavailable},
		{500, codes.Unknown},
		{501, codes.Unknown},
		{502, codes.Unavailable},
		{503, codes.Unavailable},
		{504, codes.Unavailable},
	}

	for _, tc := range tests {
		if got := CodeFromHTTP(tc.status); got != tc.want {
			t.Errorf("CodeFromHTTP(%d) = %v; want %v", tc.status, got, tc.want)
		}
	}
}
