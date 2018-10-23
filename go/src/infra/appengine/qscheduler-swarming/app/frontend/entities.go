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

package frontend

import (
	"context"
	"fmt"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/logging"

	"infra/qscheduler/qslib/reconciler"
	"infra/qscheduler/qslib/scheduler"
)

const stateEntityKind = "qschedulerStateEntity"

// qschedulerStateEntity is the datastore entity used to store state for a given
// qscheduler pool, in a few protobuf binaries.
type qschedulerStateEntity struct {
	_kind string `gae:"$kind,qschedulerStateEntity"`

	QSPoolID string `gae:"$id"`

	// SchedulerData is the qslib/scheduler.Scheduler object serialized to
	// protobuf binary format.
	SchedulerData []byte `gae:",noindex"`

	// ReconcilerData is the qslib/reconciler.State object serialized to protobuf
	// binary format.
	ReconcilerData []byte `gae:",noindex"`

	// ConfigData is the SchedulerPoolConfig object, serialized to protobuf
	// binary format.
	ConfigData []byte `gae:",noindex"`
}

// save persists the given SchdulerPool to datastore.
func save(ctx context.Context, q *SchedulerPool) {
	logging.Infof(ctx, "Calling save")

	var sd, rd []byte
	var err error
	if sd, err = proto.Marshal(q.scheduler); err != nil {
		panic(err)
	}

	if rd, err = proto.Marshal(q.reconciler); err != nil {
		panic(err)
	}

	entity := &qschedulerStateEntity{
		QSPoolID:       q.poolID,
		SchedulerData:  sd,
		ReconcilerData: rd,
	}

	if err := datastore.Put(ctx, entity); err != nil {
		panic(err)
	}

}

// load loads the SchedulerPool with the given id from datastore and returns it.
func load(ctx context.Context, poolID string) *SchedulerPool {
	logging.Infof(ctx, "Calling load")

	dsts := []*qschedulerStateEntity{}
	// TODO(akeshet): Do we need to refer to QSPoolID by string even though it
	// the id / key type of this entity? This seems brittle.
	q := datastore.NewQuery(stateEntityKind).Eq("QSPoolID", poolID)
	datastore.GetAll(ctx, q, &dsts)

	if len(dsts) != 1 {
		panic(fmt.Sprintf("Unexpected result length %d != 1", len(dsts)))
	}

	dst := dsts[0]
	r := new(reconciler.State)
	s := new(scheduler.Scheduler)
	if err := proto.Unmarshal(dst.ReconcilerData, r); err != nil {
		panic(nil)
	}
	if err := proto.Unmarshal(dst.SchedulerData, s); err != nil {
		panic(nil)
	}

	return &SchedulerPool{
		poolID:     dst.QSPoolID,
		reconciler: r,
		scheduler:  s,
	}
}
