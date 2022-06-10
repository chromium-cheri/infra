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

package frontend

import (
	"context"

	"go.chromium.org/luci/common/logging"
	swarming "go.chromium.org/luci/swarming/proto/api"
)

// DummyQSchedulerServer implements the QSchedulerServer interface.
//
// This implementation does simple priority matching or whatever.
type DummyQSchedulerServer struct{}

// AssignTasks implements QSchedulerServer.
func (s *DummyQSchedulerServer) AssignTasks(ctx context.Context, r *swarming.AssignTasksRequest) (resp *swarming.AssignTasksResponse, err error) {
	// TODO: this is where you look up the priority queues for bots matching
	// `r`, then return tasks from those queue(s)
	logging.Debugf(ctx, "TODO: implement dummy AssignTasks")
	return &swarming.AssignTasksResponse{}, nil
}

// NotifyTasks implements QSchedulerServer.
func (s *DummyQSchedulerServer) NotifyTasks(ctx context.Context, r *swarming.NotifyTasksRequest) (resp *swarming.NotifyTasksResponse, err error) {
	// TODO: this is where you buffer task notifications, so you can reply in
	// AssignTasks with task ids based on priority. Probably you want to assign
	// the task to a sharded queue for the derived priority or something, idk.
	logging.Debugf(ctx, "TODO: implement dummy NotifyTasks")
	return &swarming.NotifyTasksResponse{}, nil
}

// unimplemented stuff

// GetCallbacks implements QSchedulerServer.
func (s *DummyQSchedulerServer) GetCallbacks(ctx context.Context, r *swarming.GetCallbacksRequest) (resp *swarming.GetCallbacksResponse, err error) {
	panic("unimplemented: dummy scheduler doesn't do callbacks")
}

// GetCancellations implements QSchedulerServer.
func (s *DummyQSchedulerServer) GetCancellations(ctx context.Context, r *swarming.GetCancellationsRequest) (resp *swarming.GetCancellationsResponse, err error) {
	panic("unimplemented: dummy scheduler doesn't do cancellations")
}
