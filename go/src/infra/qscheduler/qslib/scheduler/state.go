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
func (s *State) addRequest(requestID string, request *task.Request, t time.Time) {
	if _, ok := s.getRequest(requestID); ok {
		// Request already exists, simply notify that it should be idle at the
		// given time.
		s.notify("", requestID, t)
	} else {
		s.QueuedRequests[requestID] = request
	}
}

// markIdle implements MarkIdle for a given state.
func (s *State) markIdle(workerID string, labels task.LabelSet, t time.Time) {
	worker, ok := s.Workers[workerID]
	if !ok {
		// This is a new worker, create it and return.
		s.Workers[workerID] = &Worker{ConfirmedTime: tutils.TimestampProto(t), Labels: labels}
		return
	}

	// Ignore call if our state is newer.
	if !tutils.Timestamp(worker.ConfirmedTime).Before(t) {
		return
	}

	worker.ConfirmedTime = tutils.TimestampProto(t)
	worker.Labels = labels

	if worker.isIdle() {
		// Our worker was already idle and we've updated its labels and time, so
		// we're done.
		return
	}

	previousRequestID := worker.RunningTask.RequestId
	s.removeRunningRequestOnWorker(previousRequestID, workerID)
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
	s.ensureCache()
	if wid, ok := s.RunningRequestsCache[requestID]; ok {
		return s.Workers[wid].RunningTask.Request, true
	}
	r, ok := s.QueuedRequests[requestID]
	return r, ok
}

// updateRequest fixes stale opinion about the given request.
func (s *State) updateRequest(requestID string, workerID string, t time.Time, request *task.Request) {
	request.ConfirmedTime = tutils.TimestampProto(t)

	s.ensureCache()
	allegedWorkerID := s.RunningRequestsCache[requestID]
	if allegedWorkerID == workerID {
		// Our state is right, so we're done.
		return
	}

	if allegedWorkerID != "" {
		// The request is running on a different worker than expected, take our
		// worker out of the scheduling pool because we don't know what task it is
		// running. If it is idle, it will be marked idle and returned to scheduler
		// pool by a future call.
		//
		// TODO(akeshet): There is a complication here, that is not yet addressed.
		// Suppose the following order of events occurs:
		// 1) At t=0 Request R1 and Worker W1 are both added to state and marked idle.
		// 2) Scheduler runs and matches R1 to W1. Now the allegedWorker for R1 = W1,
		//    but both entities still have t=0 confirmed time.
		// 3) We get a notify(R1, worker="", t=1).
		// 4) Therefore, we delete both R1 and W1.
		//
		// It's not clear if #4 was the right thing to do, this somewhat depends on
		// whether the extra notify from #3 is just a transient state prior to the
		// job being reaped to the worker, or if it is permanent or authoritatively
		// true. We are erring strongly on the side of it being authoritative, but
		// that means we might end up deleting R1, W1 just prior to another
		// notify(R1, W1, t=2), and therefore we are making an account billing error.
		//
		// It's not clear yet how to resolve this. It may be necessary to add some
		// grace period or hyteresis window after a scheduling decision, during which
		// we will temporarily treat our state as authoritative even if it is contradicted
		// by a notify call.
		s.removeRunningRequestOnWorker(requestID, allegedWorkerID)
		delete(s.Workers, allegedWorkerID)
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
		// Our state is right, so just update its time and we're done.
		worker.ConfirmedTime = tutils.TimestampProto(t)
		return
	}

	// We have the wrong opinion of which task was running on this worker.
	// Unconditionally, remove the alleged request from cache. It will either be
	// removed from the worker or the worker will be deleted below.
	s.ensureCache()
	s.removeRunningRequestOnWorker(allegedRequestID, workerID)
	if requestID == "" {
		// Worker should be idle.
		s.markIdle(workerID, worker.Labels, t)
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
