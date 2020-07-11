// Copyright 2020 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package dirmeta

import (
	"google.golang.org/protobuf/proto"

	dirmetapb "infra/tools/dirmeta/proto"
)

// Mapping is a mapping from a directory to its metadata.
//
// It wraps the corresponding protobuf message and adds utility functions.
type Mapping dirmetapb.Mapping

// Proto converts m back to the protobuf message.
func (m *Mapping) Proto() *dirmetapb.Mapping {
	return (*dirmetapb.Mapping)(m)
}

// Merge merges metadata from src to dest, where dst contains inherited metadata
// and src contains directory-specific metadata.
//
// The current implementation is just proto.Merge, but it may change in the
// future.
func Merge(dst, src *dirmetapb.Metadata) {
	proto.Merge(dst, src)
}
