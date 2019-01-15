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
	// TODO(akeshet): This doesn't need to be an estimate.
	lengthEstimate int
	head           *prioritizedRequestNode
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

	l.lengthEstimate--
}

// Remove removes the given item from the linked list. If the given item is not an element
// of the linked list, then list may become corrupted.
func (l *prioritizedRequestLinkedList) Prepend(v *requestWithID) {
	newHead := &prioritizedRequestNode{next: l.head, value: v}
	if l.head != nil {
		l.head.prev = newHead
	}
	l.head = newHead
	l.lengthEstimate++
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

	throttledAccounts := make(map[AccountID]bool)
	for aid, remaining := range remainingBeforeThrottle {
		if remaining <= 0 {
			throttledAccounts[aid] = true
		}
	}

	for id, req := range state.queuedRequests {
		var p int
		if throttledAccounts[req.accountID] {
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
		if len(p) == 0 {
			output[priority] = &prioritizedRequestLinkedList{}
			continue
		}
		sort.SliceStable(p, func(i, j int) bool {
			return p[i].Request.enqueueTime.Before(p[j].Request.enqueueTime)
		})
		current := &prioritizedRequestNode{value: p[0]}
		output[priority] = &prioritizedRequestLinkedList{head: current, lengthEstimate: len(p)}
		for i := 1; i < len(p); i++ {
			next := &prioritizedRequestNode{value: p[i], prev: current}
			current.next = next
			current = next
		}
	}

	return output
}
