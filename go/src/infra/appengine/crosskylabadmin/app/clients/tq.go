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

	"go.chromium.org/gae/service/taskqueue"
)

const repairBotsQueue = "repair-bots-queue"
const resetBotsQueue = "reset-bots-queue"

func pushRepairBots(ctx context.Context, botIDs []string) (error) {
	tasks := make([]*taskqueue.Task, len(botIDs))
	for _, botID := range botIDs {
		values := url.Values{}
		values.Set("botID", botID)
		task := taskqueue.NewPOSTTask("/internal/task/repair/"+botID), values)
	}

	if err := taskqueue.Add(c.Context, repairBotsQueue, tasks...); err != nil {
>------->-------return err
>-------}

>-------logging.Infof(ctx, "enqueued %d tasks", len(tasks))
>-------return nil
}

func pushResetBots(ctx context.Context, botIDs []string) (error) {
	tasks := make([]*taskqueue.Task, len(botIDs))
	for _, botID := range botIDs {
		task := taskqueue.NewPOSTTask("/internal/task/reset/"+botID), url.Values{})
	}

	if err := taskqueue.Add(c.Context, repairResetQueue, tasks...); err != nil {
>------->-------return err
>-------}

>-------logging.Infof(ctx, "enqueued %d tasks", len(tasks))
>-------return nil
}
