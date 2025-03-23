// Package protoradix implements a mutable radix tree with the feature that the
// tree itself is a generic, serializable, proto message.
//
// This is adapted from the MIT licensed code at:
//
//	https://github.com/armon/go-radix/blob/54df44f2176c4a553657a4f0dbe6fdb108288be3/radix.go
package protoradix

// TODO: infra.git currently uses an older go proto generator which
// is not compatible with editions or the opaque Go API so I'm
// commenting this out to avoid tripping folks (probably me) up when
// they run `go generate ./...`.
//
// Make this go:generate line live again once that's fixed.
//////go:generate cproto -use-grpc-plugin

import (
	"strings"

	"google.golang.org/protobuf/proto"
)

// Message is a proto.Message type constraint which also captures that
// proto.Message implementations are comparable (i.e. they are
// pointer-to-struct and so can be checked with `==`).
type Message interface {
	comparable
	proto.Message
}

// Tree implements a radix tree. This can be treated as a
// Dictionary abstract data type. The main advantage over
// a standard hash map is prefix-based lookups and
// ordered iteration,
type Tree[V Message] struct {
	root   *Node
	values []V
	size   int
	// set to true when values are zero'd from `values`
	hasDeletes bool
}

func (t *Tree[V]) addValue(v V) uint64 {
	var zero V
	if len(t.values) == 0 {
		t.values = append(t.values, zero)
	}

	t.size++

	var idx uint64
	if v != zero {
		idx = uint64(len(t.values))
		t.values = append(t.values, v)
	}

	return idx
}

func (t *Tree[V]) removeValue(valIdx uint64) V {
	var ret V

	if valIdx > 0 {
		ret = t.values[valIdx]
		var zero V
		t.values[valIdx] = zero
		t.hasDeletes = true
	}

	t.size--
	return ret
}

func (t *Tree[V]) getLeafValue(valIdx uint64) V {
	if valIdx == 0 {
		var zero V
		return zero
	}
	return t.values[valIdx]
}

// Len is used to return the number of elements in the tree
func (t *Tree[V]) Len() int {
	return t.size
}

// longestPrefix finds the length of the shared prefix
// of two strings
func longestPrefix(k1, k2 string) int {
	var i int
	for i = 0; i < min(len(k1), len(k2)); i++ {
		if k1[i] != k2[i] {
			break
		}
	}
	return i
}

// Insert is used to add a newentry or update
// an existing entry. Returns true if an existing record is updated.
func (t *Tree[V]) Insert(s string, v V) (V, bool) {
	var parent *Node
	var zero V
	n := t.root
	if n == nil {
		n = &Node{}
		t.root = n
	}
	search := s
	prefixLen := 0
	for {
		// Handle key exhaution
		if len(search) == 0 {
			if n.HasValueIdx() {
				oldIdx := n.GetValueIdx()
				old := t.values[oldIdx]

				switch {
				case old != zero:
					t.values[oldIdx] = v
				case old == zero && v == zero:
					// value index and t.values[oldIdx] stay the same
				case old == zero && v != zero:
					// NOTE: Do not update size here - we already were counting this leaf
					// in t.size, we just need to add a value for it.
					idx := len(t.values)
					t.values = append(t.values, v)
					n.SetValueIdx(uint64(idx))
				}

				return old, true
			} else {
				n.SetValueIdx(t.addValue(v))
				return zero, false
			}
		}

		// Look for the child
		parent = n
		n = nodeGetChild(n, search[0])

		// No child, create one
		if n == nil {
			addChild(parent,
				Node_builder{
					Prefix:   proto.String(search),
					ValueIdx: proto.Uint64(t.addValue(v)),
				}.Build())
			return zero, false
		}

		// Determine longest prefix of the search key on match
		commonPrefix := longestPrefix(search, n.GetPrefix())
		prefixLen += commonPrefix
		if commonPrefix == len(n.GetPrefix()) {
			search = search[commonPrefix:]
			continue
		}

		// Split the node
		child := Node_builder{
			Prefix: proto.String(search[:commonPrefix]),
		}.Build()
		nodeUpdateChild(parent, search[0], child)

		// Restore the existing node
		n.SetPrefix(n.GetPrefix()[commonPrefix:])
		addChild(child, n)

		valIdx := t.addValue(v)

		// If the new key is a subset, add to this node
		search = search[commonPrefix:]
		if len(search) == 0 {
			child.SetValueIdx(valIdx)
			return zero, false
		}

		// Create a new child for the node
		addChild(child, Node_builder{
			Prefix:   proto.String(search),
			ValueIdx: proto.Uint64(valIdx),
		}.Build())
		return zero, false
	}
}

// Delete is used to delete a key, returning the previous
// value and if it was deleted
func (t *Tree[V]) Delete(s string) (V, bool) {
	var parent *Node
	var label byte
	var zero V
	n := t.root
	search := s
	for {
		// Check for key exhaution
		if len(search) == 0 {
			if n.HasValueIdx() {
				// TODO: refactor to remove goto?
				goto DELETE
			}
			break
		}

		// Look for a child
		parent = n
		label = search[0]
		n = nodeGetChild(n, label)
		if n == nil {
			break
		}

		// Consume the search prefix
		prefix := n.GetPrefix()
		if strings.HasPrefix(search, prefix) {
			search = search[len(prefix):]
		} else {
			break
		}
	}
	return zero, false

DELETE:
	// Delete the leaf
	val := t.removeValue(n.GetValueIdx())
	n.ClearValueIdx()

	// Check if we should delete this node from the parent
	if parent != nil && len(n.GetChildren()) == 0 {
		nodeDelChild(parent, label)
	}

	// Check if we should merge this node
	if n != t.root && len(n.GetChildren()) == 1 {
		nodeMergeChild(n)
	}

	// Check if we should merge the parent's other child
	if parent != nil && parent != t.root && len(parent.GetChildren()) == 1 && !parent.HasValueIdx() {
		nodeMergeChild(parent)
	}

	return val, true
}

// DeletePrefix is used to delete the subtree under a prefix
// Returns how many nodes were deleted
// Use this to delete large subtrees efficiently
func (t *Tree[V]) DeletePrefix(s string) int {
	return t.deletePrefix(nil, t.root, s)
}

// delete does a recursive deletion
func (t *Tree[V]) deletePrefix(parent, n *Node, prefix string) int {
	// Check for key exhaustion
	if len(prefix) == 0 {
		// Remove the leaf node
		subTreeSize := 0
		//recursively walk from all children of the node to be deleted
		recursiveWalk(nil, n, func(_ Key, valIdx uint64) bool {
			subTreeSize++
			t.removeValue(valIdx)
			// we don't need to ClearLeaf because this whole subtree will be dropped.
			return false
		})
		n.ClearValueIdx()
		n.SetChildren(nil) // deletes the entire subtree

		// Check if we should merge the parent's other child
		if parent != nil && parent != t.root && len(parent.GetChildren()) == 1 && !parent.HasValueIdx() {
			nodeMergeChild(parent)
		}
		return subTreeSize
	}

	// Look for a child
	child := nodeGetChild(n, prefix[0])
	childPfx := child.GetPrefix()
	if child == nil || (!strings.HasPrefix(childPfx, prefix) && !strings.HasPrefix(prefix, childPfx)) {
		return 0
	}

	// Consume the search prefix
	if len(childPfx) > len(prefix) {
		prefix = prefix[len(prefix):]
	} else {
		prefix = prefix[len(childPfx):]
	}
	return t.deletePrefix(n, child, prefix)
}

// Get is used to lookup a specific key, returning
// the value and if it was found
func (t *Tree[V]) Get(s string) (V, bool) {
	n := t.root
	search := s
	for {
		// Check for key exhaution
		if len(search) == 0 {
			if n.HasValueIdx() {
				return t.getLeafValue(n.GetValueIdx()), true
			}
			break
		}

		// Look for a child
		n = nodeGetChild(n, search[0])
		if n == nil {
			break
		}

		// Consume the search prefix
		nodePfx := n.GetPrefix()
		if strings.HasPrefix(search, nodePfx) {
			search = search[len(nodePfx):]
		} else {
			break
		}
	}
	var zero V
	return zero, false
}

type Key []string

// TODO: preallocate Key as some function of t.Len()?

func (k Key) String() string {
	return strings.Join(k, "")
}

// LongestPrefix is like Get, but instead of an
// exact match, it will return the longest prefix match.
func (t *Tree[V]) LongestPrefix(s string) (Key, V, bool) {
	var last *Node
	n := t.root
	search := s
	var prefixStack Key
	for {
		// Look for a leaf node
		if n.HasValueIdx() {
			last = n
		}

		// Check for key exhaution
		if len(search) == 0 {
			break
		}

		// Look for a child
		n = nodeGetChild(n, search[0])
		if n == nil {
			break
		}

		// Consume the search prefix
		nodePfx := n.GetPrefix()
		if strings.HasPrefix(search, nodePfx) {
			search = search[len(nodePfx):]
			prefixStack = append(prefixStack, nodePfx)
		} else {
			break
		}
	}
	if last != nil {
		return prefixStack, t.getLeafValue(last.GetValueIdx()), true
	}
	var zero V
	return prefixStack, zero, false
}

// Minimum is used to return the minimum value in the tree
func (t *Tree[V]) Minimum() (Key, V, bool) {
	n := t.root
	var prefixStack Key
	for {
		prefixStack = append(prefixStack, n.GetPrefix())
		if n.HasValueIdx() {
			return prefixStack, t.getLeafValue(n.GetValueIdx()), true
		}
		if children := n.GetChildren(); len(children) > 0 {
			n = children[0]
		} else {
			break
		}
	}
	var zero V
	return prefixStack, zero, false
}

// Maximum is used to return the maximum value in the tree
func (t *Tree[V]) Maximum() (Key, V, bool) {
	n := t.root
	var prefixStack Key
	for {
		prefixStack = append(prefixStack, n.GetPrefix())
		children := n.GetChildren()
		if num := len(children); num > 0 {
			n = children[num-1]
			continue
		}
		if n.HasValueIdx() {
			return prefixStack, t.getLeafValue(n.GetValueIdx()), true
		}
		break
	}
	var zero V
	return prefixStack, zero, false
}
