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

package app

import (
	"fmt"

	"go.chromium.org/luci/common/errors"
	"golang.org/x/net/context"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
)

// taskerServerImpl implements the fleet.TaskerServer interface.
type taskerServerImpl struct {
	*swarmingClientFactory
}

func (*taskerServerImpl) TriggerRepairOnIdle(context.Context, *fleet.TriggerRepairOnIdleRequest) (resp *fleet.TaskerTasksResponse, err error) {
	defer func() {
		err = grpcfy(err)
	}()

	return nil, fmt.Errorf("Not Implemented")
}

func (*taskerServerImpl) TriggerRepairOnRepairFailed(context.Context, *fleet.TriggerRepairOnRepairFailedRequest) (resp *fleet.TaskerTasksResponse, err error) {
	defer func() {
		err = grpcfy(err)
	}()

	return nil, fmt.Errorf("Not Implemented")
}

func (*taskerServerImpl) EnsureBackgroundTasks(c context.Context, req *fleet.EnsureBackgroundTasksRequest) (resp *fleet.TaskerTasksResponse, err error) {
	defer func() {
		err = grpcfy(err)
	}()

	bses, err := getBotSummariesFromDatastore(c, req.Selectors)
	if err != nil {
		return nil, errors.Annotate(err, "failed to obtain requested bots from datastore").Err()
	}
	for _, bse := range bses {
		ensureBackgroundTasksForBot(c, req, bse.DutID)
	}
}

func (*taskerServerImpl) ListScheduledTasks(context.Context, *fleet.ListScheduledTasksRequest) (resp *fleet.TaskerTasksResponse, err error) {
	defer func() {
		err = grpcfy(err)
	}()

	return nil, fmt.Errorf("Not Implemented")
}
