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

// prioritizedRequest represents a request along with the computed priority
// for it (based on quota account balance, max fanout for that account, and
// FIFO ordering).
type prioritizedRequest struct {
	RequestID RequestID
	Request   *request
}

// orderedRequests represents a priority-sorted slice of requests.
type orderedRequests []prioritizedRequest

// prioritizeRequests computes the priority of requests from state.Requests.
//
// The computed priority is based on:
//   - Quota account balances: requests are assigned a priority based on what
//     buckets their account has positive balance for.
//   - Max fanout: for any given account, if there are more than the max fanout
//     number of already running, then further jobs will be deprioritized to the
//     FreeBucket.
//   - FIFO ordering as a tiebreaker.
//
// This function does not modify state or config.
func (s *Scheduler) prioritizeRequests(jobsPerAccount map[AccountID]int) [NumPriorities + 1][]*prioritizedRequest {
	state := s.state

	var prioritized [NumPriorities + 1][]*prioritizedRequest
	// Preallocate slices at each priority level to avoid the need for any resizing later.
	for i := range prioritized {
		prioritized[i] = make([]*prioritizedRequest, 0, len(s.state.queuedRequests))
	}

	throttledAccounts := make(map[AccountID]bool)
	for aid, remaining := range jobsPerAccount {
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

		prioritized[p] = append(prioritized[p], &prioritizedRequest{
			Request:   req,
			RequestID: id,
		})
	}

	for _, p := range prioritized {
		sort.SliceStable(p, func(i, j int) bool {
			return p[i].Request.enqueueTime.Before(p[j].Request.enqueueTime)
		})
	}

	return prioritized
}
