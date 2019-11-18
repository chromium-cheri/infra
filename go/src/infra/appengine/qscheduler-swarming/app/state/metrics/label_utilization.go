// Copyright 2019 The LUCI Authors.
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

package metrics

import (
	"sync"

	"go.chromium.org/luci/common/data/stringset"

	"infra/qscheduler/qslib/scheduler"
)

type labelUtilization struct {
	// Running is the number of Running bots with a given label.
	Running int64
	// Idle is the number of Idle bots with a given label.
	Idle int64
}

// labelUtilizationCounter computes utilization rate for labels that have
// been requested as non-provisionable labels by tasks. To avoid the common
// problem of gauge metrics not resetting, it keeps a growing cache of all
// such labels labels that were known per scheduler_id.
//
// labelUtilizationCounter is concurrency safe.
type labelUtilizationCounter struct {
	// lock is held while mutating labelUtilizationCounter
	lock sync.Mutex

	// knownLabels caches all the non-provisionable labels that have been
	// encountered for a particular scheduler_id.
	knownLabels map[string]stringset.Set
}

func newUtilizationCounter() *labelUtilizationCounter {
	return &labelUtilizationCounter{
		knownLabels: make(map[string]stringset.Set),
	}
}

// Compute computes and returns the utilization rate of all non-provisionable
// labels for a given scheduler.
//
// It is concurrency safe.
func (luc *labelUtilizationCounter) Compute(schedulerID string, s *scheduler.Scheduler) map[string]*labelUtilization {
	luc.lock.Lock()
	defer luc.lock.Unlock()

	known, ok := luc.knownLabels[schedulerID]
	if !ok {
		known = stringset.New(0)
		luc.knownLabels[schedulerID] = known
	}

	for _, req := range s.GetWaitingRequests() {
		for _, l := range req.BaseLabels {
			known.Add(l)
		}
	}

	for _, w := range s.GetWorkers() {
		if req := w.RunningRequest(); req != nil {
			for _, l := range req.BaseLabels {
				known.Add(l)
			}
		}
	}

	utils := make(map[string]*labelUtilization, len(known))
	// Provide zero values for all known labels, so that gauge metrics
	// will be reset to zero if the label is no longer used by any tasks.
	for l := range known {
		utils[l] = &labelUtilization{}
	}

	for _, w := range s.GetWorkers() {
		for l := range w.Labels {
			if known.Has(l) {
				if w.IsIdle() {
					utils[l].Idle++
				} else {
					utils[l].Running++
				}
			}
		}
	}

	return utils
}
