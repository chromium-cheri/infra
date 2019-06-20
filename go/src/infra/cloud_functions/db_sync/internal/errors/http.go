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
	"google.golang.org/grpc/codes"
)

// CodeFromHTTP returns a status code mapped from the given HTTP status:
//  - All HTTP statuses below 400 are considered as OK.
//  - For other statuses, see:
//    https://github.com/grpc/grpc/blob/master/doc/http-grpc-status-mapping.md
//  - For all other statuses not mentioned above, Unknown will be returned.
func CodeFromHTTP(s int) codes.Code {
	if s < 400 {
		return codes.OK
	}

	if c, ok := httpToCode[s]; ok {
		return c
	}

	return codes.Unknown
}

// Mapping taken from:
// https://github.com/grpc/grpc/blob/master/doc/http-grpc-status-mapping.md
//
// Additional mappings:
//  - 409 (Conflict): AlreadyExists
var httpToCode = map[int]codes.Code{
	400: codes.Internal,
	401: codes.Unauthenticated,
	403: codes.PermissionDenied,
	404: codes.Unimplemented,
	409: codes.AlreadyExists,
	429: codes.Unavailable,
	502: codes.Unavailable,
	503: codes.Unavailable,
	504: codes.Unavailable,
}
