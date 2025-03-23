package protoradix

import (
	"cmp"
	"slices"
)

func findChild[V Message](n *node[V], label byte) (children []*node[V], idx int, found bool) {
	children = n.children
	idx, found = slices.BinarySearchFunc(children, label, func(n *node[V], target byte) int {
		return cmp.Compare(n.prefix[0], target)
	})
	return
}

func addChild[V Message](parent, child *node[V]) {
	children, idx, _ := findChild(parent, child.prefix[0])
	parent.children = slices.Insert(children, idx, child)
}

func nodeUpdateChild[V Message](parent *node[V], label byte, child *node[V]) {
	children, idx, found := findChild(parent, label)
	if !found {
		panic("replacing missing edge")
	}
	children[idx] = child
}

func nodeGetChild[V Message](parent *node[V], label byte) *node[V] {
	children, idx, found := findChild(parent, label)
	if found {
		return children[idx]
	}
	return nil
}

func nodeDelChild[V Message](parent *node[V], label byte) {
	children, idx, found := findChild(parent, label)
	if found {
		parent.children = slices.Delete(children, idx, idx+1)
	}
}

func nodeMergeChild[V Message](n *node[V]) {
	child := n.children[0]
	n.prefix = n.prefix + child.prefix
	n.value = child.value
	n.children = child.children
}
