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
