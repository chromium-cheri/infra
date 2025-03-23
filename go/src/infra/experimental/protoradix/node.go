package protoradix

import (
	"cmp"
	"fmt"
	"slices"

	"google.golang.org/protobuf/proto"
)

type node[V Message] struct {
	prefix   string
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

func (n *node[V]) findChild(label byte) (children []*node[V], idx int, found bool) {
	children = n.children
	idx, found = slices.BinarySearchFunc(children, label, func(n *node[V], target byte) int {
		return cmp.Compare(n.prefix[0], target)
	})
	return
}

func (n *node[V]) addChild(child *node[V]) {
	children, idx, _ := n.findChild(child.prefix[0])
	n.children = slices.Insert(children, idx, child)
}

func (n *node[V]) updateChild(label byte, child *node[V]) {
	children, idx, found := n.findChild(label)
	if !found {
		panic("replacing missing edge")
	}
	children[idx] = child
}

func (n *node[V]) getChild(label byte) *node[V] {
	children, idx, found := n.findChild(label)
	if found {
		return children[idx]
	}
	return nil
}

func (n *node[V]) delChild(label byte) {
	children, idx, found := n.findChild(label)
	if found {
		n.children = slices.Delete(children, idx, idx+1)
	}
}

func (n *node[V]) mergeChild() {
	child := n.children[0]
	n.prefix = n.prefix + child.prefix
	n.value = child.value
	n.children = child.children
}
