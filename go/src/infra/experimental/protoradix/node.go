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
	pfx = append(slices.Clip(pfx), n.prefix)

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

func (n *node[V]) addChild(child *node[V]) {
	label := child.prefix[0]
	idx, _ := n.labels.find(label)

	n.labels.set(label)
	n.children = slices.Insert(n.children, idx, child)
}

func (n *node[V]) updateChild(child *node[V]) {
	label := child.prefix[0]
	idx, _ := n.labels.find(label)
	n.children[idx] = child
}

func (n *node[V]) getChild(label byte) *node[V] {
	idx, found := n.labels.find(label)
	if found {
		return n.children[idx]
	}
	return nil
}

func (n *node[V]) delChild(label byte) {
	idx, found := n.labels.find(label)
	if found {
		n.labels.unset(label)
		n.children = slices.Delete(n.children, idx, idx+1)
	}
}

func (n *node[V]) mergeChild() {
	child := n.children[0]
	n.prefix = n.prefix + child.prefix
	n.value = child.value
	n.labels = child.labels
	n.children = child.children
}
