package protoradix

import (
	"slices"
	"strings"
)

// WalkFn is used when walking the tree. Takes a
// key and value, returning if iteration should
// be terminated.
type WalkFn[V Message] func(k Key, v V) bool

func (w WalkFn[V]) lowLevel(t *Tree[V]) func(pfx Key, valIdx uint64) bool {
	return func(pfx Key, valIdx uint64) bool {
		return w(pfx, t.getLeafValue(valIdx))
	}
}

// Walk is used to walk the tree
func (t *Tree[V]) Walk(fn WalkFn[V]) {
	recursiveWalk(nil, t.root, fn.lowLevel(t))
}

// WalkPrefix is used to walk the tree under a prefix
func (t *Tree[V]) WalkPrefix(prefix string, fn WalkFn[V]) {
	lowFn := fn.lowLevel(t)
	n := t.root
	search := prefix
	var prefixStack Key
	for {
		prefixStack = append(prefixStack, n.GetPrefix())
		// Check for key exhaustion
		if len(search) == 0 {
			recursiveWalk(prefixStack, n, lowFn)
			return
		}

		// Look for a child
		n = nodeGetChild(n, search[0])
		if n == nil {
			return
		}

		// Consume the search prefix
		nodePfx := n.GetPrefix()
		if strings.HasPrefix(search, nodePfx) {
			search = search[len(nodePfx):]
			continue
		}
		if strings.HasPrefix(nodePfx, search) {
			prefixStack = append(prefixStack, nodePfx)
			// Child may be under our search prefix
			recursiveWalk(prefixStack, n, lowFn)
		}
		return
	}
}

// WalkPath is used to walk the tree, but only visiting nodes
// from the root down to a given leaf. Where WalkPrefix walks
// all the entries *under* the given prefix, this walks the
// entries *above* the given prefix.
func (t *Tree[V]) WalkPath(path string, fn WalkFn[V]) {
	lowFn := fn.lowLevel(t)
	n := t.root
	search := path
	var prefixStack Key
	for {
		// Visit the leaf values if any
		if n.HasValueIdx() && lowFn(prefixStack, n.GetValueIdx()) {
			return
		}

		// Check for key exhaution
		if len(search) == 0 {
			return
		}

		// Look for a child
		n = nodeGetChild(n, search[0])
		if n == nil {
			return
		}

		// Consume the search prefix
		nodePfx := n.GetPrefix()
		if strings.HasPrefix(search, nodePfx) {
			prefixStack = append(prefixStack, nodePfx)
			search = search[len(nodePfx):]
		} else {
			break
		}
	}
}

// recursiveWalk is used to do a pre-order walk of a node
// recursively. Returns true if the walk should be aborted
func recursiveWalk(pfx Key, n *Node, fn func(pfx Key, valIdx uint64) bool) bool {
	// Visit the leaf values if any
	if n.HasValueIdx() && fn(pfx, n.GetValueIdx()) {
		return true
	}

	// Recurse on the children
	i := 0
	children := n.GetChildren()
	k := len(children) // keeps track of number of children in previous iteration
	pfx = slices.Clip(pfx)
	for i < k {
		child := children[i]
		childPfx := append(pfx, child.GetPrefix())
		if recursiveWalk(childPfx, child, fn) {
			return true
		}
		// It is a possibility that the WalkFn modified the node we are
		// iterating on. If there are no more children, mergeChild happened,
		// so the last child became the current node n, on which we'll
		// iterate one last time.
		children = n.GetChildren()
		if len(children) == 0 {
			if len(pfx) > 0 { // DeletePrefix passes nil
				pfx[len(pfx)-1] = n.GetPrefix()
			}
			return recursiveWalk(pfx, n, fn)
		}
		// If there are now less children than in the previous iteration,
		// then do not increment the loop index, since the current index
		// points to a new child. Otherwise, get to the next index.
		if len(children) >= k {
			i++
		}
		k = len(children)
	}
	return false
}
