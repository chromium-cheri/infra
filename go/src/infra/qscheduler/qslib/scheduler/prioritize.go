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

type requestLinkedList struct {
	length int
	head   *requestNode
}

type requestNode struct {
	request *request
	next    *requestNode
	prev    *requestNode
}

// Remove removes the given item from the linked list. If the given item is not an element
// of the linked list, then list may become corrupted.
func (r *requestLinkedList) Remove(n *requestNode) {
	prev := n.prev
	next := n.next

	if next != nil {
		next.prev = prev
	}

	if prev != nil {
		prev.next = next
	} else {
		r.head = next
	}

	r.length--
}

// Prepend prepends a node with the given value to the linked list.
func (r *requestLinkedList) Prepend(v *request) {
	newHead := &requestNode{next: r.head, request: v}
	if r.head != nil {
		r.head.prev = newHead
	}
	r.head = newHead
	r.length++
}

// toLinkedList converts a list of request, requestID tuples into a linked list.
func toLinkedList(requests []*request) *requestLinkedList {
	if len(requests) == 0 {
		return &requestLinkedList{}
	}

	// Allocate all nodes in one go, in contiguous memory.
	nodes := make([]requestNode, len(requests))
	for i := 0; i < len(requests); i++ {
		if i != len(requests)-1 {
			nodes[i].next = &nodes[i+1]
		}
		if i != 0 {
			nodes[i].prev = &nodes[i-1]
		}
		nodes[i].request = requests[i]
	}
	return &requestLinkedList{head: &nodes[0], length: len(nodes)}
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
func (s *Scheduler) prioritizeRequests(jobsUntilThrottled map[AccountID]int) [NumPriorities + 1]*requestLinkedList {
	state := s.state

	var prioritized [NumPriorities + 1][]*request
	// Preallocate slices at each priority level to avoid the need for any resizing later.
	for i := range prioritized {
		prioritized[i] = make([]*request, 0, len(s.state.queuedRequests))
	}

	for _, req := range state.queuedRequests {
		var p int
		if jobsUntilThrottled[req.accountID] <= 0 {
			p = FreeBucket
		} else {
			p = BestPriorityFor(state.balances[req.accountID])
		}

		prioritized[p] = append(prioritized[p], req)
	}

	var output [NumPriorities + 1]*requestLinkedList
	for priority, p := range prioritized {
		sort.SliceStable(p, func(i, j int) bool {
			return p[i].enqueueTime.Before(p[j].enqueueTime)
		})
		output[priority] = toLinkedList(p)
	}

	return output
}
