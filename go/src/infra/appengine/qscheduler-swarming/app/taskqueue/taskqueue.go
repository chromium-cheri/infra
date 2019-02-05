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

// Package taskqueue implements task queue dispatchers and handlers used
// within this qscheduler app.
package taskqueue

import (
	"context"

	"cloud.google.com/go/bigquery"
	"github.com/pkg/errors"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/appengine/tq"
	"go.chromium.org/luci/common/logging"

	"infra/qscheduler/qslib/metrics"
)

// Dispatcher is global Task Queue dispatcher used by the qscheduler service.
//
// It serializes and routes Task Queue tasks. The tasks are registered in
// the constructors below. The router is installed in 'backend' module only,
// since we executed tasks only there.
var Dispatcher = tq.Dispatcher{BaseURL: "/internal/tq/"}

func init() {
	Dispatcher.RegisterTask(&metrics.EventList{}, flushTaskEvents, "flush-task-events", nil)
}

func flushTaskEvents(ctx context.Context, payload proto.Message) error {
	events, ok := payload.(*metrics.EventList)
	if !ok {
		return errors.New("flushTaskEvents received invalid proto message")
	}

	logging.Debugf(ctx, "Writing %d events", len(events.Events))

	client, err := bigquery.NewClient(ctx, info.AppID(ctx))
	if err != nil {
		return err
	}

	table := client.Dataset("qs_events").Table("task_events")
	i := table.Inserter()
	return i.Put(ctx, events.Events)
}
