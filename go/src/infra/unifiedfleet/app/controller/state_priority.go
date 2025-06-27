// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package controller

import (
	"context"
	"regexp"
	"slices"

	"go.chromium.org/luci/common/logging"

	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	"go.chromium.org/infra/unifiedfleet/app/config"
)

// getTopStateReq returns the top prioritized state change request along with
// the remaining requests (the new pending requests).
//
// When multiple requests have the same top priority, the one coming later wins,
// so the relative order in sorting matters.
func getTopStateReq(ctx context.Context, user string, askingState ufspb.State, originalRecord *ufspb.StateRecord) (*ufspb.StateRequest, []*ufspb.StateRequest) {
	// Merge (dedup by user) the incoming req with the existing pending reqs.
	// Put incoming req always as the first one, so after (stable) sorting, it
	// will still be the first one in its group of priority.
	// Don't use map to merge. It wipes the order.
	allReqs := []*stateReqWithPriority{buildStateReqWithPriority(ctx, user, askingState)}

	if u := originalRecord.GetUser(); u != user {
		allReqs = append(allReqs, buildStateReqWithPriority(ctx, u, originalRecord.GetState()))
	}

	for _, r := range originalRecord.GetPendingRequests() {
		if r.GetUser() == user {
			continue
		}
		allReqs = append(allReqs, buildStateReqWithPriority(ctx, r.GetUser(), r.GetState()))
	}

	// We sort the slice by priority in DESC order, i.e. the higher priority is
	// bfore a lower priority in the result slice.
	slices.SortStableFunc(allReqs, func(a, b *stateReqWithPriority) int {
		if a.priority > b.priority {
			return -1
		}
		if a.priority < b.priority {
			return 1
		}
		return 0
	})

	// No priority needed in the returned values.
	result := make([]*ufspb.StateRequest, len(allReqs))
	for i := range allReqs {
		result[i] = &ufspb.StateRequest{User: allReqs[i].user, State: allReqs[i].state}
	}
	logging.Debugf(ctx, "The state prioritized req for %q is %v", originalRecord.GetResourceName(), result)
	return result[0], result[1:]
}

// buildStateReqWithPriority builds the struct of buildStateReqWithPriority.
func buildStateReqWithPriority(ctx context.Context, user string, state ufspb.State) *stateReqWithPriority {
	return &stateReqWithPriority{
		user:     user,
		state:    state,
		priority: getStateReqPriority(ctx, user, state),
	}
}

// A struct to store the state change request with its priority.
type stateReqWithPriority struct {
	user     string
	state    ufspb.State
	priority uint32
}

// getStateReqPriority gets the priority based the state change request user and
// state value based on the UFS configuration.
//
// We return 0 (the lowest priority) as the default or on any errors, to prevent
// any unexpected state overwriting.
func getStateReqPriority(ctx context.Context, user string, state ufspb.State) uint32 {
	priorityCfg := config.Get(ctx).GetStateChangeReqPriority()
	for _, cfg := range priorityCfg.GetPriorities() {
		if !regexp.MustCompile(cfg.GetUserRegexp()).MatchString(user) {
			continue
		}
		states := cfg.GetIncludedStates()
		if len(states) == 0 {
			states = allStates()
		}
		states = removeSubsetStates(cfg.GetExcludedStates(), states)
		for _, s := range states {
			if state == s {
				return cfg.GetPriority()
			}
		}
	}
	logging.Warningf(ctx, "Cannot find state priority for %q %s (return the lowest priority instead)", user, state)
	return 0
}

// allStates returns all state enums.
func allStates() []ufspb.State {
	res := []ufspb.State{}
	for k := range ufspb.State_name {
		res = append(res, ufspb.State(k))
	}
	return res
}

// removeSubsetStates returns the states in the main set but not subset.
func removeSubsetStates(subset, mainSet []ufspb.State) []ufspb.State {
	subsetMap := make(map[ufspb.State]struct{}, len(subset))
	for _, s := range subset {
		subsetMap[s] = struct{}{}
	}
	res := []ufspb.State{}
	for _, k := range mainSet {
		if _, ok := subsetMap[k]; !ok {
			res = append(res, k)
		}
	}
	return res
}
