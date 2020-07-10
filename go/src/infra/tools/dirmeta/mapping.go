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
	ret := &Mapping{
		Dirs: make(map[string]*dirmetapb.Metadata, len(m.Dirs)),
	}

	expanded := m.Expand()

	// Process directories in the shorest-path to longest-path order,
	// such that, when computing the expanded metadata for a given directory,
	// we only need to check the nearest ancestor.
	for _, dir := range m.dirsSortedByLength() {
		if ancestor := expanded.nearestAncestor(dir); ancestor == nil {
			ret.Dirs[dir] = m.Dirs[dir]
		} else if m.Dirs[dir] != nil {
			meta := proto.Clone(m.Dirs[dir]).(*dirmetapb.Metadata)
			excludeSame(meta.ProtoReflect(), ancestor.ProtoReflect())
			if !isEmpty(meta.ProtoReflect()) {
				ret.Dirs[dir] = meta
			}
		}
	}

	return ret
}

// exclude mutates m in place to clear fields that have same values as ones
// in exclude.
func excludeSame(m, exclude protoreflect.Message) {
	m.Range(func(f protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		switch {
		case !exclude.Has(f):
			// It cannot be the same.
			return true

		case f.Kind() == protoreflect.MessageKind:
			// Recurse.
			excludeSame(v.Message(), exclude.Get(f).Message())
			// Clear the field if it became empty.
			if isEmpty(v.Message()) {
				m.Clear(f)
			}

		case f.Cardinality() == protoreflect.Repeated:
			panic("Reduce() is not implemented for repeated fields. We don't have them as of writing")

		case scalarValuesEqual(v, exclude.Get(f), f.Kind()):
			m.Clear(f)
		}
		return true
	})
}

// scalarValuesEqual returns true if a and b are determined to be equal.
// May return false negatives.
func scalarValuesEqual(a, b protoreflect.Value, kind protoreflect.Kind) bool {
	switch kind {
	case protoreflect.BoolKind:
		return a.Bool() == b.Bool()
	case protoreflect.EnumKind:
		return a.Enum() == b.Enum()
	case protoreflect.Int32Kind, protoreflect.Int64Kind:
		return a.Int() == b.Int()
	case protoreflect.FloatKind, protoreflect.DoubleKind:
		return a.Float() == b.Float()
	case protoreflect.StringKind:
		return a.String() == b.String()
	default:
		return false
	}
}

// Expand returns a new mapping where each dir has attributes inherited
// from the parent dir.
func (m *Mapping) Expand() *Mapping {
	ret := &Mapping{
		Dirs: make(map[string]*dirmetapb.Metadata, len(m.Dirs)),
	}

	// Process directories in the shorest-path to longest-path order,
	// such that, when computing the reduced metadata for a given directory,
	// we only need to check the nearest ancestor.
	for _, dir := range m.dirsSortedByLength() {
		if ancestor := ret.nearestAncestor(dir); ancestor == nil {
			ret.Dirs[dir] = m.Dirs[dir]
		} else if m.Dirs[dir] != nil {
			meta := proto.Clone(ancestor).(*dirmetapb.Metadata)
			proto.Merge(meta, m.Dirs[dir])
			ret.Dirs[dir] = meta
		}
	}

	return ret
}

// nearestAncestor returns metadata of the nearest ancestor.
func (m *Mapping) nearestAncestor(dir string) *dirmetapb.Metadata {
	for {
		parent := path.Dir(dir)
		if parent == dir {
			// We have reached the root.
			return nil
		}
		dir = parent

		if meta, ok := m.Dirs[dir]; ok {
			return meta
		}
	}
}

// dirsSortedByLength returns directory names sorted by length.
// Directory "." is treated as shortest of all.
func (m *Mapping) dirsSortedByLength() []string {
	ret := make([]string, 0, len(m.Dirs))
	for k := range m.Dirs {
		ret = append(ret, k)
	}
	sort.Slice(ret, func(i, j int) bool {
		// "." is considered shortest of all.
		if ret[i] == "." {
			return true
		}
		return len(ret[i]) < len(ret[j])
	})
	return ret
}

// isEmpty returns true if m has no defined fields.
func isEmpty(m protoreflect.Message) bool {
	found := false
	m.Range(func(f protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		found = true
		return false
	})
	return !found
}
