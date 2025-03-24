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

func typeUrl[V Message]() string {
	var zero V
	return fmt.Sprintf("type.googleapis.com/%s", zero.ProtoReflect().Descriptor().FullName())
}

// ToProto returns an marshalable EncodedTree.
//
// Returns an error if any of the values cannot be marshaled.
func (t *Tree[V]) ToProto() (*EncodedTree, error) {
	root, err := t.root.toProto(nil)
	if err != nil {
		return nil, err
	}
	return EncodedTree_builder{
		Root:    root,
		TypeUrl: proto.String(typeUrl[V]()),
	}.Build(), nil
}

func FromProto[V Message](e *EncodedTree) (*Tree[V], error) {
	if expected := typeUrl[V](); e.GetTypeUrl() != expected {
		return nil, fmt.Errorf("unexpected type url %q, expected %q", e.GetTypeUrl(), expected)
	}

	root, count, err := nodeFromProto[V](nil, e.GetRoot())
	if err != nil {
		return nil, err
	}
	ret := &Tree[V]{root: root, size: count}

	return ret, nil
}
