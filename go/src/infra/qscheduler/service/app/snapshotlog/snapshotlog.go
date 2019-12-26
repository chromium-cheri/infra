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

// Package snapshotlog captures a snapshot for scheduler and inserts it to BQ.
package snapshotlog

import (
	"context"

	"cloud.google.com/go/bigquery"
	"go.chromium.org/luci/common/bq"

	"infra/qscheduler/qslib/protos/metrics"
	"infra/qscheduler/service/app/eventlog"
)

const (
	// DatasetID is name of BQ dataset.
	DatasetID = "qs_states"
	// TableID is name of BQ table.
	TableID = "scheduler_states"
)

// SchedulerStates inserts the current scheduler state to bigquery asynchronously.
func SchedulerStates(ctx context.Context, states ...*metrics.SchedulerState) error {
	rows := make([]bigquery.ValueSaver, len(states))
	for i, v := range states {
		rows[i] = &bq.Row{Message: v}
	}
	return get(ctx).Insert(ctx, rows...)
}

var contextKey = "schedulerstates"

// Use installs inserter into c.
func Use(c context.Context, inserter eventlog.AsyncBqInserter) context.Context {
	return context.WithValue(c, &contextKey, inserter)
}

// get returns the BqInserter in c, or panics.
// See also Use.
func get(c context.Context) eventlog.AsyncBqInserter {
	return c.Value(&contextKey).(eventlog.AsyncBqInserter)
}
