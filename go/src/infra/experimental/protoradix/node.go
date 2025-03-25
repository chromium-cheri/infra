package protoradix

import (
	"fmt"
	"slices"

	"google.golang.org/protobuf/proto"
)

type node[V Message] struct {
	prefix   string
	labels   labels
	children []*node[V]
	value    V // nil means 'no value'
}

func (n *node[V]) hasValue() bool {
	if n == nil {
		return false
	}
	var zero V
	return n.value != zero
}

func (n *node[V]) toProto(pfx Key) (*Node, error) {
	pfx = append(pfx, n.prefix)

	out := &Node{}
	out.SetPrefix(n.prefix)

	if n.hasValue() {
		dat, err := proto.Marshal(n.value)
		if err != nil {
			return nil, fmt.Errorf("while marshaling value %q: %w", pfx, err)
		}
		out.SetValue(dat)
	}

	outChilds := make([]*Node, len(n.children))
	for i, child := range n.children {
		outChild, err := child.toProto(pfx)
		if err != nil {
			return nil, err
		}
		outChilds[i] = outChild
	}
	out.SetChildren(outChilds)

	return out, nil
}

func nodeFromProto[V Message](pfx Key, n *Node) (*node[V], int, error) {
	pfx = append(pfx, n.GetPrefix())

	out := &node[V]{prefix: n.GetPrefix()}

	totalCount := 0

	if valueBytes := n.GetValue(); valueBytes != nil {
		totalCount = 1
		out.value = out.value.ProtoReflect().New().Interface().(V)
		err := proto.Unmarshal(valueBytes, out.value)
		if err != nil {
			return nil, 0, fmt.Errorf("%q: %w", pfx, err)
		}
	}

	for _, child := range n.GetChildren() {
		outChild, count, err := nodeFromProto[V](pfx, child)
		if err != nil {
			return nil, totalCount, err
		}
		totalCount += count
		out.addChild(outChild)
	}
	return out, totalCount, nil
}

func (n *node[V]) addChild(child *node[V]) {
	label := child.prefix[0]
	idx, _ := n.labels.find(label)

	n.labels.set(label)
	n.children = slices.Insert(n.children, idx, child)
}

func (n *node[V]) updateChild(child *node[V]) (replaced *node[V]) {
	label := child.prefix[0]
	idx, _ := n.labels.find(label)
	replaced = n.children[idx]
	n.children[idx] = child
	return
}

func (n *node[V]) getChild(label byte) *node[V] {
	idx, found := n.labels.find(label)
	if found {
		return n.children[idx]
	}
	return nil
}

func (n *node[V]) delChild(label byte) (removed *node[V]) {
	idx, found := n.labels.find(label)
	if found {
		removed = n.children[idx]
		n.labels.unset(label)
		n.children = slices.Delete(n.children, idx, idx+1)
	}
	return
}

func (n *node[V]) mergeChild() {
	child := n.children[0]
	n.prefix = n.prefix + child.prefix
	n.value = child.value
	n.labels = child.labels
	n.children = child.children
}
