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

package clients

import (
	"net/url"

	"golang.org/x/net/context"
	"go.chromium.org/gae/service/taskqueue"
	"go.chromium.org/luci/common/logging"
)

const repairBotsQueue = "repair-bots"
const resetBotsQueue = "reset-bots"

func repairTask(dn string) *taskqueue.Task {
	values := url.Values{}
	values.Set("dutName", dn)
	return taskqueue.NewPOSTTask("/internal/task/repair/"+dn, values)
}

func resetTask(dn string) *taskqueue.Task {
	values := url.Values{}
	values.Set("dutName", dn)
	return taskqueue.NewPOSTTask("/internal/task/reset/"+dn, values)
}

func pushDuts(ctx context.Context, dutNames []string, queueName string, taskGenerator func(string) *taskqueue.Task) (error) {
	tasks := make([]*taskqueue.Task, len(dutNames))
	for _, dn := range dutNames {
		tasks = append(tasks, taskGenerator(dn))
	}
	if err := taskqueue.Add(ctx, queueName, tasks...); err != nil {
		return err
	}
	logging.Infof(ctx, "enqueued %d tasks", len(tasks))
	return nil
}

func pushRepairDuts(ctx context.Context, dutNames []string) (error) {
	return pushDuts(ctx, dutNames, repairBotsQueue, repairTask)
}

func pushResetDuts(ctx context.Context, dutNames []string) (error) {
	return pushDuts(ctx, dutNames, resetBotsQueue, resetTask)
}
