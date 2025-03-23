package protoradix

import (
	"cmp"
	"slices"
)

func findChild(n *Node, label byte) (children []*Node, idx int, found bool) {
	children = n.GetChildren()
	idx, found = slices.BinarySearchFunc(children, label, func(n *Node, target byte) int {
		return cmp.Compare(n.GetPrefix()[0], target)
	})
	return
}

func addChild(n *Node, child *Node) {
	children, idx, _ := findChild(n, child.GetPrefix()[0])
	n.SetChildren(slices.Insert(children, idx, child))
}

func nodeUpdateChild(n *Node, label byte, child *Node) {
	children, idx, found := findChild(n, label)
	if !found {
		panic("replacing missing edge")
	}
	children[idx] = child
}

func nodeGetChild(n *Node, label byte) *Node {
	children, idx, found := findChild(n, label)
	if found {
		return children[idx]
	}
	return nil
}

func nodeDelChild(n *Node, label byte) {
	children, idx, found := findChild(n, label)
	if found {
		n.SetChildren(slices.Delete(children, idx, idx+1))
	}
}

func nodeMergeChild(n *Node) {
	child := n.GetChildren()[0]
	n.SetPrefix(n.GetPrefix() + child.GetPrefix())
	if child.HasValueIdx() {
		n.SetValueIdx(child.GetValueIdx())
	} else {
		n.ClearValueIdx()
	}
	n.SetChildren(child.GetChildren())
}
