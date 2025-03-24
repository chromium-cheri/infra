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
// Returns an error if any of the values cannot be marshaled.
func (t *Tree[V]) ToProto() (*EncodedTree, error) {
	var zero V

	root, err := t.root.toProto(nil)
	if err != nil {
		return nil, err
	}
	return EncodedTree_builder{
		Root:    root,
		TypeUrl: proto.String(fmt.Sprintf("type.googleapis.com/%s", zero.ProtoReflect().Descriptor().FullName())),
		Size:    proto.Uint64(uint64(t.size)),
	}.Build(), nil
}
