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
	"time"

	"infra/qscheduler/qslib/tutils"
	"infra/qscheduler/qslib/types/task"
)

// notify that implements Scheduler.Notify for a given State.
func (s *State) notify(workerID string, requestID string, t time.Time) {
	// Fix request if stale.
	if requestID != "" {
		request := s.getRequest(requestID)
		stale := request != nil && tutils.Timestamp(request.ConfirmedTime).Before(t)
		if stale {
			s.fixRequest(requestID, workerID, t, request)
		}
	}

	// Fix worker if stale.
	if workerID != "" {
		worker := s.Workers[workerID]
		stale := worker != nil && tutils.Timestamp(worker.ConfirmedTime).Before(t)
		if stale {
			s.fixWorker(requestID, workerID, t, worker)
		}
	}
}

// getRequest looks up the given requestID among either the running or queued
// tasks, and returns it if it exists (nil otherwise).
func (s *State) getRequest(requestID string) *task.Request {
	if wid, ok := s.RunningRequestsCache[requestID]; ok {
		return s.Workers[wid].RunningTask.Request
	} else {
		return s.QueuedRequests[requestID]
	}
}

// fixRequest fixes stale opinion about the given request.
func (s *State) fixRequest(requestID string, workerID string, t time.Time, request *task.Request) {
	request.ConfirmedTime = tutils.TimestampProto(t)
	allegedWorkerID := s.RunningRequestsCache[requestID]
	if allegedWorkerID != workerID {
		// We have the wrong opinion of which worker is running this task.
		// Delete the previously alleged worker unconditionally.
		delete(s.Workers, allegedWorkerID)
		delete(s.RunningRequestsCache, requestID)
		if workerID == "" {
			// Request should be queued, although it is not. Fix by putting it in
			// queue.
			s.QueuedRequests[requestID] = request
		}
		// Note: In the case where workerID != "", we still do not attempt to fix
		// opinion about the worker here. That will be handled by fixWorker if it is
		// correct to do so (i.e. only if the worker opinion was also stale).
	}
}

// fixWorker fixes stale opinion about the given worker.
func (s *State) fixWorker(requestID string, workerID string, t time.Time, worker *Worker) {
	worker.ConfirmedTime = tutils.TimestampProto(t)
	var allegedRequestID string
	if !worker.isIdle() {
		allegedRequestID = worker.RunningTask.RequestId
	}
	if allegedRequestID != requestID {
		// We have the wrong opinion of which task was running on this worker.
		// Unconditionally, remove the alleged request from cache. It will be either
		// removed from worker or the worker will be deleted below.
		delete(s.RunningRequestsCache, allegedRequestID)
		if requestID == "" {
			// Worker should be idle.
			worker.RunningTask = nil
		} else {
			// Delete the worker, because even though we know which request is running
			// on it we have no way to retroactively determine which Priority it was
			// scheduled at.
			delete(s.Workers, workerID)
		}
	}
}
