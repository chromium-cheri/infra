package protoradix

import (
	"fmt"

	"google.golang.org/protobuf/proto"
)

// ToMap is used to walk the tree and convert it into a map
func (t *Tree[V]) ToMap() map[string]V {
	out := make(map[string]V, t.size)
	t.Walk(func(k Key, v V) bool {
		out[k.String()] = v
		return false
	})
	return out
}

// ToProto returns an marshalable EncodedTree.
//
// Returns an error if any of the values cannot be marshaled or if t is not
// Compact.
func (t *Tree[V]) ToProto() (*EncodedTree, error) {
	if !t.IsCompact() {
		return nil, fmt.Errorf("tree is not compact")
	}

	var zero V
	url := fmt.Sprintf("type.googleapis.com/%s", zero.ProtoReflect().Descriptor().FullName())

	values := make([][]byte, len(t.values))
	for i, val := range t.values {
		dat, err := proto.Marshal(val)
		if err != nil {
			return nil, fmt.Errorf("while marshaling value %d: %w", i, err)
		}
		values[i] = dat
	}

	return EncodedTree_builder{
		Root:    t.root,
		TypeUrl: &url,
		Values:  values,
	}.Build(), nil
}

// IsCompact returns true if t contains no deletions.
func (t *Tree[V]) IsCompact() bool {
	return !t.hasDeletes
}

// Compact will return a compacted version of `t` if `t` includes deletions, or
// `t` if there were no deletions.
func (t *Tree[V]) Compact() *Tree[V] {
	// if we have exactly the same number of values as size, it means there were
	// no deletions.
	if t.IsCompact() {
		return t
	}

	ret := &Tree[V]{}
	t.Walk(func(s Key, v V) bool {
		ret.Insert(s.String(), v)
		return true
	})
	return ret
}
