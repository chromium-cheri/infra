// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"bytes"
	"context"
	"hash/maphash"
	"sync/atomic"

	"infra/build/siso/o11y/clog"
)

const bigMapArraySize = 32 << 20

// bigMap is originally designed by
// https://github.com/pcc/ninja/commit/05cddede820a641a1d7793d7f90423e0cf63c3b3.
// This is the lock free hash table from path to node mapping.
type bigMap struct {
	seed  maphash.Seed
	nodes [bigMapArraySize]atomic.Pointer[Node] // *Node
	n     atomic.Int64
}

// node returns *Node for key.
func (bm *bigMap) node(key []byte) *Node {
	h := maphash.Bytes(bm.seed, key)
	slot := &bm.nodes[h&(bigMapArraySize-1)]
	var newHead *Node
	var search *Node
	for {
		head := slot.Load()
		search = head
		for search != nil {
			if bytes.Equal([]byte(search.path), key) {
				return search
			}
			search = search.next
		}
		if newHead == nil {
			newHead = &Node{path: string(key)}
			bm.n.Add(1)
		}
		newHead.next = head
		if slot.CompareAndSwap(head, newHead) {
			return newHead
		}
	}
}

// lookup returns *Node for key if exists.
func (bm *bigMap) lookup(key string) (*Node, bool) {
	h := maphash.Bytes(bm.seed, []byte(key))
	node := bm.nodes[h&(bigMapArraySize-1)].Load()
	for node != nil {
		if node.path == key {
			return node, true
		}
		node = node.next
	}
	return nil, false
}

// freeze freezes bigMap as []*Node, and assign sequence id in *Node.
func (bm *bigMap) freeze(ctx context.Context) []*Node {
	nodes := make([]*Node, 0, bm.n.Load()+1)
	nodes = append(nodes, nil) // 0: invalid target.
	id := 1
	clog.Infof(ctx, "freeze bigmap")
	maxDepth := 0
	for i := range bigMapArraySize {
		n := bm.nodes[i].Load()
		depth := 0
		for n != nil {
			n.id = id
			id++
			nodes = append(nodes, n)
			n = n.next
			depth++
		}
		maxDepth = max(depth, maxDepth)
	}
	clog.Infof(ctx, "nodes=%d max deps=%d", len(nodes), maxDepth)
	return nodes
}
