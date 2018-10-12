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
	"fmt"

	"infra/qscheduler/qslib/types/task"
	"infra/qscheduler/qslib/types/vector"
)

// applyAssignment applies the given Assignment to state.
func (s *State) applyAssignment(m *Assignment) {
	s.validateAssignment(m)
	worker := s.Workers[m.WorkerId]
	var cost *vector.Vector

	if m.Type == Assignment_PREEMPT_WORKER {
		cost = s.Workers[m.WorkerId].RunningTask.Cost.Copy()
		// Refund the cost of the preempted task, unless the old task's account no
		// longer exists.
		oldAcc := worker.RunningTask.Request.AccountId
		if _, ok := s.Balances[oldAcc]; ok {
			oldBal := s.Balances[oldAcc].Plus(*cost)
			s.Balances[oldAcc] = &oldBal
		}

		// Charge the preempting account for the cost of the preempted task.
		newAcc := s.QueuedRequests[m.RequestId].AccountId
		newBal := s.Balances[newAcc].Minus(*cost)
		s.Balances[newAcc] = &newBal

		// Remove the preempted job and return it to the queue.
		s.enqueueRequest(m.TaskToAbort)
	} else {
		cost = vector.New()
	}

	s.startRunning(m.RequestId, m.WorkerId, m.Priority, cost)
}

// validateAssignment ensures that all the expected preconditions of the given
// Assignment are true, and panics otherwise.
func (s *State) validateAssignment(m *Assignment) {
	workerID := m.WorkerId
	worker, ok := s.Workers[workerID]
	if !ok {
		panic(fmt.Sprintf("No worker with id %s", workerID))
	}
	if m.Type == Assignment_IDLE_WORKER {
		if !worker.isIdle() {
			panic(fmt.Sprintf("Worker %s is not idle, it is running task %s.",
				m.WorkerId, worker.RunningTask.RequestId))
		}
	} else if m.Type == Assignment_PREEMPT_WORKER {
		if worker.isIdle() {
			panic(fmt.Sprintf("Worker %s is idle, expected running task %s.",
				m.WorkerId, m.TaskToAbort))
		}
		runningID := worker.RunningTask.RequestId
		if runningID != m.TaskToAbort {
			panic(fmt.Sprintf("Worker %s is running task %s, expected %s.", workerID,
				runningID, m.TaskToAbort))
		}
	} else {
		panic(fmt.Sprintf("Unknown assignment type %s.", m.Type))
	}

	if _, ok := s.QueuedRequests[m.RequestId]; !ok {
		panic(fmt.Sprintf("No request with id %s.", m.RequestId))
	}
}

// startRunning starts the given requestID on the given workerID.
// It does not validate inputs, so it should only be called if that worker
// and request currently exist and are idle.
func (s *State) startRunning(requestID string, workerID string,
	priority int32, initialCost *vector.Vector) {
	s.ensureCache()
	rt := &task.Run{
		Priority:  priority,
		Request:   s.QueuedRequests[requestID],
		Cost:      initialCost,
		RequestId: requestID,
	}
	s.Workers[workerID].RunningTask = rt
	delete(s.QueuedRequests, requestID)
	s.RunningRequestsCache[requestID] = workerID
}

// deleteWorker deletes the worker with the given ID (along with any task
// it is running).
func (s *State) deleteWorker(workerID string) {
	if worker, ok := s.Workers[workerID]; ok {
		if !worker.isIdle() {
			s.ensureCache()
			delete(s.RunningRequestsCache, worker.RunningTask.RequestId)
		}
		delete(s.Workers, workerID)
	}
}

// reendqueueRequest moves the given request back into the queue, if it exists
// and is running. Otherwise it does nothing.
func (s *State) enqueueRequest(requestID string) {
	s.ensureCache()
	if workerID, ok := s.RunningRequestsCache[requestID]; ok {
		worker := s.Workers[workerID]
		request := worker.RunningTask.Request
		worker.RunningTask = nil
		delete(s.RunningRequestsCache, requestID)
		s.QueuedRequests[requestID] = request
	}
}

// ensureCache ensures that the running request cache exists and regenerates it
// if necessary. It should be called before attempting to access
// RunningRequestCache.
func (s *State) ensureCache() {
	if s.RunningRequestsCache == nil {
		s.regenCache()
	}
}

// regenCache recomputes and stores the RunningRequestsCache.
func (s *State) regenCache() {
	s.RunningRequestsCache = make(map[string]string)
	for wid, w := range s.Workers {
		if !w.isIdle() {
			rid := w.RunningTask.RequestId
			if existing, ok := s.RunningRequestsCache[rid]; ok {
				panic(fmt.Sprintf(
					"Duplicate workers %s and %s assigned to a single request %s",
					wid, existing, rid))
			}
			s.RunningRequestsCache[w.RunningTask.RequestId] = wid
		}
	}
}
