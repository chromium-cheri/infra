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
	"time"

	"infra/qscheduler/qslib/tutils"
	"infra/qscheduler/qslib/types/task"
	"infra/qscheduler/qslib/types/vector"
)

// AddRequest enqueues a new task request.
func (s *State) addRequest(id string, request *task.Request, t time.Time) {
	// TODO(akeshet): Handle already-enqueued task.
	// TODO(akeshet): Handle already-running task.
	s.QueuedRequests[id] = request
}

// markIdle is a helper that implements MarkIdle for a given state.
func (s *State) markIdle(id string, labels task.LabelSet, t time.Time) {
	worker, ok := s.Workers[id]
	if !ok {
		worker = &Worker{ConfirmedTime: tutils.TimestampProto(t), Labels: labels}
		s.Workers[id] = worker
	}

	previousRequest, ok := worker.markIdle(labels, t)
	if ok {
		delete(s.RunningRequestsCache, previousRequest)
	}
}

// notify that implements Scheduler.Notify for a given State.
func (s *State) notify(workerID string, requestID string, t time.Time) {
	// Update request if our state is stale.
	if requestID != "" {
		request, ok := s.getRequest(requestID)
		stale := ok && tutils.Timestamp(request.ConfirmedTime).Before(t)
		if stale {
			s.updateRequest(requestID, workerID, t, request)
		}
	}

	// Update worker if our state is stale.
	if workerID != "" {
		worker, ok := s.Workers[workerID]
		stale := ok && tutils.Timestamp(worker.ConfirmedTime).Before(t)
		if stale {
			s.updateWorker(requestID, workerID, t, worker)
		}
	}
}

// getRequest looks up the given requestID among either the running or queued
// tasks, and returns (the request it if it exists, boolean indication if request exists).
func (s *State) getRequest(requestID string) (*task.Request, bool) {
	if wid, ok := s.RunningRequestsCache[requestID]; ok {
		return s.Workers[wid].RunningTask.Request, true
	}
	r, ok := s.QueuedRequests[requestID]
	return r, ok
}

// updateRequest fixes stale opinion about the given request.
func (s *State) updateRequest(requestID string, workerID string, t time.Time, request *task.Request) {
	request.ConfirmedTime = tutils.TimestampProto(t)

	allegedWorkerID := s.RunningRequestsCache[requestID]
	if allegedWorkerID == workerID {
		// Our state is right, so we're done.
		return
	}

	if allegedWorkerID != "" {
		// The request is running on a different worker than expected, take our
		// worker out of the scheduling pool because we don't know what task it is
		// running. If it is idle, it will be marked idle by a future call.
		delete(s.Workers, allegedWorkerID)
		delete(s.RunningRequestsCache, requestID)
	}

	if workerID == "" {
		// Request should be queued, although it is not. Fix this by putting the
		// request into the queue.
		s.QueuedRequests[requestID] = request
	}
}

// updateWorker fixes stale opinion about the given worker.
func (s *State) updateWorker(requestID string, workerID string, t time.Time, worker *Worker) {
	var allegedRequestID string
	if !worker.isIdle() {
		allegedRequestID = worker.RunningTask.RequestId
	}

	if allegedRequestID == requestID {
		// Our state is right, so just update it's time and we're done.
		worker.ConfirmedTime = tutils.TimestampProto(t)
		return
	}

	// We have the wrong opinion of which task was running on this worker.
	// Unconditionally, remove the alleged request from cache. It will either be
	// either be removed from the worker or the worker will be deleted below.
	delete(s.RunningRequestsCache, allegedRequestID)
	if requestID == "" {
		// Worker should be idle.
		worker.markIdle(worker.Labels, t)
	} else {
		// Delete the worker, because even though we know which request is running
		// on it we have no way to retroactively determine which Priority it was
		// scheduled at.
		delete(s.Workers, workerID)
	}
}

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
		oldReq := worker.RunningTask.Request
		s.removeRunningRequestOnWorker(m.TaskToAbort, m.WorkerId)
		s.QueuedRequests[m.TaskToAbort] = oldReq
	} else {
		cost = vector.New()
	}

	s.startRequestOnWorker(m.RequestId, m.WorkerId, m.Priority, cost)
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

// startRequestOnWorker starts the given requestID on the given workerID.
// It does not validate inputs, so it should only be called if that worker
// and request currently exist and are idle.
func (s *State) startRequestOnWorker(requestID string, workerID string,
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

// removeRunningRequestOnWorker removes the given requestID from the given worker.
// It does not validate inputs, so it should only be called if that request
// is running on that worker.
func (s *State) removeRunningRequestOnWorker(requestID string, workerID string) {
	s.ensureCache()
	s.Workers[workerID].RunningTask = nil
	delete(s.RunningRequestsCache, requestID)
}

// getRunningWorkerID returns the workerID that is running the given request,
// if it exists (nil otherwise) and a bool indication of if it exists.
func (s *State) getRunningWorkerID(requestID string) (string, bool) {
	s.ensureCache()
	workerID, ok := s.RunningRequestsCache[requestID]
	return workerID, ok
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
