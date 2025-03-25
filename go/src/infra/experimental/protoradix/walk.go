package protoradix

import (
	"slices"
	"strings"
)

// WalkFn is used when walking the tree. Takes a
// key and value, returning if iteration should
// be terminated.
type WalkFn[V Message] func(k Key, v V) bool

// Walk is used to walk the tree
func (t *Tree[V]) Walk(fn WalkFn[V]) {
	t.recursiveWalk(nil, t.root, fn)
}

// WalkPrefix is used to walk the tree under a prefix
func (t *Tree[V]) WalkPrefix(prefix string, fn WalkFn[V]) {
	n := t.root
	search := prefix
	var prefixStack Key
	for {
		prefixStack = append(prefixStack, n.prefix)
		// Check for key exhaustion
		if len(search) == 0 {
			t.recursiveWalk(prefixStack, n, fn)
			return
		}

		// Look for a child
		n = n.getChild(search[0])
		if n == nil {
			return
		}

		// Consume the search prefix
		nodePfx := n.prefix
		if strings.HasPrefix(search, nodePfx) {
			search = search[len(nodePfx):]
			continue
		}
		if strings.HasPrefix(nodePfx, search) {
			prefixStack = append(prefixStack, nodePfx)
			// Child may be under our search prefix
			t.recursiveWalk(prefixStack, n, fn)
		}
		return
	}
}

// WalkPath is used to walk the tree, but only visiting nodes
// from the root down to a given leaf. Where WalkPrefix walks
// all the entries *under* the given prefix, this walks the
// entries *above* the given prefix.
func (t *Tree[V]) WalkPath(path string, fn WalkFn[V]) {
	n := t.root
	search := path
	var prefixStack Key
	for {
		// Visit the leaf values if any
		if n.hasValue() && fn(prefixStack, n.value) {
			return
		}

		// Check for key exhaution
		if len(search) == 0 {
			return
		}

		// Look for a child
		n = n.getChild(search[0])
		if n == nil {
			return
		}

		// Consume the search prefix
		nodePfx := n.prefix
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
//
// TODO: Change this to non-recursive (explicit stack) implementation.
func (t *Tree[V]) recursiveWalk(pfx Key, n *node[V], fn func(pfx Key, val V) bool) bool {
	// Visit the leaf values if any
	if n.hasValue() && fn(pfx, n.value) {
		return true
	}

	// Recurse on the children
	i := 0
	children := n.children
	k := len(children) // keeps track of number of children in previous iteration
	pfx = slices.Clip(pfx)
	for i < k {
		child := children[i]
		childPfx := append(pfx, child.prefix)
		if t.recursiveWalk(childPfx, child, fn) {
			return true
		}
		// It is a possibility that the WalkFn modified the node we are
		// iterating on. If there are no more children, mergeChild happened,
		// so the last child became the current node n, on which we'll
		// iterate one last time.
		children = n.children
		if len(children) == 0 {
			if len(pfx) > 0 { // DeletePrefix passes nil
				pfx[len(pfx)-1] = n.prefix
			}
			return t.recursiveWalk(pfx, n, fn)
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

// rawWalk implements post-order traversal of a node.
//
// This is to support deletePrefix to allow it to remove nodes (and add them
// back to the nodePool) from the tree on the way up.
func (t *Tree[V]) rawWalk(n *node[V], fn func(n *node[V])) {
	// we could import containers/list for this and pay the interface cast and
	// indirection cost, but there is really no need.
	type entry struct {
		processed bool
		node      *node[V]
		next      *entry
	}

	head := &entry{false, n, nil}
	tail := head

	pushBack := func(processed bool, n *node[V]) {
		ent := &entry{processed, n, nil}
		tail.next = ent
		tail = ent
		if head == nil {
			head = ent
		}
	}
	popFront := func() *entry {
		ret := head
		if ret != nil {
			head = ret.next
		}
		return ret
	}

	for head != nil {
		e := popFront()
		if e.processed {
			fn(e.node)
		} else {
			for _, child := range e.node.children {
				pushBack(false, child)
			}
			pushBack(true, e.node)
		}
	}
}
