// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package server

import (
	"strings"

	"google.golang.org/grpc/codes"
)

var u = util{}

// util groups all utility methods for the package.
type util struct {
}

// firstLine extracts the first line from a multiline string.
func (*util) firstLine(s string) string {
	return strings.Split(s, "\n")[0]
}

// contains check if an element string exists in a slice.
func (*util) contains(s []string, e string) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}

// mapToCode maps an error message to a corresponding gRPC status code.
func (*util) mapToCode(errMsg string) codes.Code {
	switch {
	case strings.HasPrefix(errMsg, "Error: No such"):
		return codes.NotFound
	case strings.Contains(errMsg, "operation is not permitted"):
		return codes.PermissionDenied
	case strings.Contains(errMsg, "already exists"):
		return codes.AlreadyExists
	default:
		return codes.Unknown
	}
}
