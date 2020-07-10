// Copyright 2020 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package dirmeta

import (
	"path"
	"sort"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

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

// Reduce returns a new mapping with all redundancies removed.
func (m *Mapping) Reduce() *Mapping {
	panic("not implemented")
}

// Expand returns a new mapping where each dir has attributes inherited
// from the parent dir.
func (m *Mapping) Expand() *Mapping {
	// Process directories in the shorest-path to longest-path order,
	// such that, when computing the expanded metadata for a given directory,
	// we only need to check the nearest ancestor.

	ret := &Mapping{
		Dirs: make(map[string]*dirmetapb.Metadata, len(m.Dirs)),
	}

	// nearestAncestor returns metadata of the nearest ancestor in ret.
	nearestAncestor := func(dir string) *dirmetapb.Metadata {
		for {
			parent := path.Dir(dir)
			if parent == dir {
				// We have reached the root.
				break
			}
			dir = parent

			if meta, ok := ret.Dirs[dir]; ok {
				return meta
			}
		}

		return nil
	}

	for _, dir := range m.dirsSortedByLength() {
		if ancestor := nearestAncestor(dir); ancestor == nil {
			ret.Dirs[dir] = m.Dirs[dir]
		} else if m.Dirs[dir] != nil {
			meta := proto.Clone(ancestor).(*dirmetapb.Metadata)
			inheritAttributes(meta.ProtoReflect(), m.Dirs[dir].ProtoReflect())
			ret.Dirs[dir] = meta
		}
	}

	return ret
}

func inheritAttributes(dst, src protoreflect.Message) {
	fields := dst.Descriptor().Fields()

	for i := 0; i < fields.Len(); i++ {
		f := fields.Get(i)
		if !src.Has(f) {
			continue
		}

		if f.Kind() == protoreflect.MessageKind && dst.Has(f) {
			// Recurse.
			inheritAttributes(dst.Get(f).Message(), src.Get(f).Message())
		} else {
			dst.Set(f, src.Get(f))
		}
	}
}

// dirsSortedByLength returns directory names sorted by length.
func (m *Mapping) dirsSortedByLength() []string {
	ret := make([]string, 0, len(m.Dirs))
	for k := range m.Dirs {
		ret = append(ret, k)
	}
	sort.Slice(ret, func(i, j int) bool {
		return len(ret[i]) < len(ret[j])
	})
	return ret
}
