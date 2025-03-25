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
	"sync"

	"google.golang.org/protobuf/proto"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
)

// Message is a proto.Message type constraint which also captures that
// proto.Message implementations are comparable (i.e. they are
// pointer-to-struct and so can be checked with `==`).
type Message interface {
	comparable
	proto.Message
}

type LazyMessage[V Message] []byte

func (l LazyMessage[V]) Decode() (ret V, err error) {
	err = proto.Unmarshal(l, ret)
	return
}

var nodePoolMu sync.RWMutex
var nodePool = map[protoreflect.MessageDescriptor]*sync.Pool{}

func getNodePool[V Message]() *sync.Pool {
	var zero V
	desc := zero.ProtoReflect().Descriptor()

	nodePoolMu.RLock()
	ret := nodePool[desc]
	nodePoolMu.RUnlock()
	if ret != nil {
		return ret
	}

	nodePoolMu.Lock()
	defer nodePoolMu.Unlock()
	ret = nodePool[desc]
	if ret != nil {
		return ret
	}

	ret = &sync.Pool{New: func() any {
		return &node[V]{}
	}}

	nodePool[desc] = ret
	return ret
}

// Tree implements an adaptive radix-256 tree whose values are strongly typed
// protobuf messages.
//
// Tree is serializable to (and from) protobuf.
//
// This implementation uses a sync.Pool for node allocation, so it is
// recommended to `t.DeletePrefix("")` when you are done with the Tree to return
// nodes to the pool.
type Tree[V Message] struct {
	nodePool *sync.Pool

	root *node[V]
	size int
}

func (t *Tree[V]) newNode(prefix string, value V) *node[V] {
	if t.nodePool == nil {
		t.nodePool = getNodePool[V]()
	}
	ret := t.nodePool.New().(*node[V])
	ret.prefix = prefix
	ret.value = value
	return ret
}

func (t *Tree[V]) returnNode(n *node[V]) {
	if n == nil {
		return
	}
	var zero V
	n.value = zero
	n.children = nil
	n.labels.clear()
	t.nodePool.Put(n)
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
	var parent *node[V]
	var zero V
	if v == zero {
		// TODO: make this an error
		panic("Given nil message - use tree.Delete to remove values from the Tree")
	}

	n := t.root
	if n == nil {
		n = &node[V]{}
		t.root = n
	}
	search := s
	prefixLen := 0
	for {
		// Handle key exhaution
		if len(search) == 0 {
			hasValue := n.hasValue()
			if !hasValue {
				t.size++
			}
			old := n.value
			n.value = v
			return old, hasValue
		}

		// Look for the child
		parent = n
		n = n.getChild(search[0])

		// No child, create one
		if n == nil {
			t.size++
			parent.addChild(t.newNode(search, v))
			return zero, false
		}

		// Determine longest prefix of the search key on match
		commonPrefix := longestPrefix(search, n.prefix)
		prefixLen += commonPrefix
		if commonPrefix == len(n.prefix) {
			search = search[commonPrefix:]
			continue
		}

		// Split the node
		child := t.newNode(search[:commonPrefix], zero)
		parent.updateChild(child)

		// Restore the existing node
		n.prefix = n.prefix[commonPrefix:]
		child.addChild(n)

		t.size++

		// If the new key is a subset, add to this node
		search = search[commonPrefix:]
		if len(search) == 0 {
			child.value = v
			return zero, false
		}

		// Create a new child for the node
		child.addChild(t.newNode(search, v))
		return zero, false
	}
}

// Delete is used to delete a key, returning the previous
// value and if it was deleted
func (t *Tree[V]) Delete(s string) (V, bool) {
	var parent *node[V]
	var label byte
	var zero V
	n := t.root
	search := s
	for {
		// Check for key exhaution
		if len(search) == 0 {
			if n.hasValue() {
				// TODO: refactor to remove goto?
				goto DELETE
			}
			break
		}

		// Look for a child
		parent = n
		label = search[0]
		n = n.getChild(label)
		if n == nil {
			break
		}

		// Consume the search prefix
		prefix := n.prefix
		if strings.HasPrefix(search, prefix) {
			search = search[len(prefix):]
		} else {
			break
		}
	}
	return zero, false

DELETE:
	// Delete the leaf
	val := n.value
	t.size--
	n.value = zero

	// Check if we should delete this node from the parent
	if parent != nil && len(n.children) == 0 {
		t.returnNode(parent.delChild(label))
	}

	// Check if we should merge this node
	if n != t.root && len(n.children) == 1 {
		n.mergeChild()
	}

	// Check if we should merge the parent's other child
	if parent != nil && parent != t.root && len(parent.children) == 1 && !parent.hasValue() {
		parent.mergeChild()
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
func (t *Tree[V]) deletePrefix(parent, n *node[V], prefix string) int {
	var zero V
	// Check for key exhaustion
	if len(prefix) == 0 {
		// Remove the leaf node
		subTreeSize := 0
		t.rawWalk(n, func(n *node[V]) {
			subTreeSize++
			t.returnNode(n)
		})
		t.size -= subTreeSize
		n.value = zero

		n.labels.clear()
		n.children = nil

		// Check if we should merge the parent's other child
		if parent != nil && parent != t.root && len(parent.children) == 1 && !parent.hasValue() {
			parent.mergeChild()
		}
		return subTreeSize
	}

	// Look for a child
	child := n.getChild(prefix[0])
	if child == nil {
		return 0
	}
	childPfx := child.prefix
	if !strings.HasPrefix(childPfx, prefix) && !strings.HasPrefix(prefix, childPfx) {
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
			if n.hasValue() {
				return n.value, true
			}
			break
		}

		// Look for a child
		n = n.getChild(search[0])
		if n == nil {
			break
		}

		// Consume the search prefix
		nodePfx := n.prefix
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
	var last *node[V]
	n := t.root
	search := s
	var prefixStack Key
	for {
		// Look for a leaf node
		if n.hasValue() {
			last = n
		}

		// Check for key exhaution
		if len(search) == 0 {
			break
		}

		// Look for a child
		n = n.getChild(search[0])
		if n == nil {
			break
		}

		// Consume the search prefix
		nodePfx := n.prefix
		if strings.HasPrefix(search, nodePfx) {
			search = search[len(nodePfx):]
			prefixStack = append(prefixStack, nodePfx)
		} else {
			break
		}
	}
	if last != nil {
		return prefixStack, last.value, true
	}
	var zero V
	return prefixStack, zero, false
}

// Minimum is used to return the minimum value in the tree
func (t *Tree[V]) Minimum() (Key, V, bool) {
	n := t.root
	var prefixStack Key
	for {
		prefixStack = append(prefixStack, n.prefix)
		if n.hasValue() {
			return prefixStack, n.value, true
		}
		if children := n.children; len(children) > 0 {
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
		prefixStack = append(prefixStack, n.prefix)
		children := n.children
		if num := len(children); num > 0 {
			n = children[num-1]
			continue
		}
		if n.hasValue() {
			return prefixStack, n.value, true
		}
		break
	}
	var zero V
	return prefixStack, zero, false
}
