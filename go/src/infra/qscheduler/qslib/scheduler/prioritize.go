// Copyright 2018 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package scheduler

import (
	"sort"
)

// requestWithID is a RequestID, Request tuple.
type requestWithID struct {
	RequestID RequestID
	Request   *request
}

type prioritizedRequestLinkedList struct {
	length int
	head   *prioritizedRequestNode
}

type prioritizedRequestNode struct {
	value *requestWithID
	next  *prioritizedRequestNode
	prev  *prioritizedRequestNode
}

// Remove removes the given item from the linked list. If the given item is not an element
// of the linked list, then list may become corrupted.
func (l *prioritizedRequestLinkedList) Remove(n *prioritizedRequestNode) {
	prev := n.prev
	next := n.next

	if next != nil {
		next.prev = prev
	}

	if prev != nil {
		prev.next = next
	} else {
		l.head = n.next
	}

	l.length--
}

// Prepend prepends a node with the given value to the linked list.
func (l *prioritizedRequestLinkedList) Prepend(v *requestWithID) {
	newHead := &prioritizedRequestNode{next: l.head, value: v}
	if l.head != nil {
		l.head.prev = newHead
	}
	l.head = newHead
	l.length++
}

// toLinkedList converts a list of request, requestID tuples into a linked list.
func toLinkedList(requests []*requestWithID) *prioritizedRequestLinkedList {
	if len(requests) == 0 {
		return &prioritizedRequestLinkedList{}
	}

	// Allocate all nodes in one go, in contiguous memory.
	nodes := make([]prioritizedRequestNode, len(requests))
	for i := 0; i < len(requests); i++ {
		if i != len(requests)-1 {
			nodes[i].next = &nodes[i+1]
		}
		if i != 0 {
			nodes[i].prev = &nodes[i-1]
		}
		nodes[i].value = requests[i]
	}
	return &prioritizedRequestLinkedList{head: &nodes[0], length: len(nodes)}
}

// prioritizeRequests computes the priority of requests from state.Requests.
//
// The computed priority is based on:
//   - Quota account balances: requests are assigned a priority based on what
//     buckets their account has positive balance for.
//   - Max fanout: for any given account, if there are more than the max fanout
//     number of requests already running, requests for that account will be
//     deprioritized to the FreeBucket.
//   - FIFO ordering as a tiebreaker.
//
// This function does not modify state or config.
func (s *Scheduler) prioritizeRequests(remainingBeforeThrottle map[AccountID]int) [NumPriorities + 1]*prioritizedRequestLinkedList {
	state := s.state

	var prioritized [NumPriorities + 1][]*requestWithID
	// Preallocate slices at each priority level to avoid the need for any resizing later.
	for i := range prioritized {
		prioritized[i] = make([]*requestWithID, 0, len(s.state.queuedRequests))
	}

	for id, req := range state.queuedRequests {
		var p int
		if remainingBeforeThrottle[req.accountID] <= 0 {
			p = FreeBucket
		} else {
			accoutBalance := state.balances[req.accountID]
			p = BestPriorityFor(accoutBalance)
		}

		prioritized[p] = append(prioritized[p], &requestWithID{
			Request:   req,
			RequestID: id,
		})
	}

	var output [NumPriorities + 1]*prioritizedRequestLinkedList
	for priority, p := range prioritized {
		sort.SliceStable(p, func(i, j int) bool {
			return p[i].Request.enqueueTime.Before(p[j].Request.enqueueTime)
		})
		output[priority] = toLinkedList(p)
	}

	return output
}
