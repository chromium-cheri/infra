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

package state

import (
	"bytes"
	"compress/zlib"
	"context"
	"io/ioutil"
	"time"

	"github.com/pkg/errors"

	"github.com/golang/protobuf/proto"
	"github.com/google/uuid"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/logging"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	qproto "infra/appengine/qscheduler-swarming/app/state/proto"
	"infra/appengine/qscheduler-swarming/app/state/types"
	"infra/qscheduler/qslib/protos"
	"infra/qscheduler/qslib/reconciler"
	"infra/qscheduler/qslib/scheduler"
)

// ReadOnlyDatastore is set to true to forbid any writes to the datastore.
var ReadOnlyDatastore = false

// ErrReadOnlyDatastore is returned by functions that attempt to mutate
// datastore if ReadOnlyDatastore is set to true.
var ErrReadOnlyDatastore = errors.New("datastore is in read-only mode")

// Store implements a persistent store for types.QScheduler state.
type Store struct {
	entityID string
}

// NewStore creates a new store.
func NewStore(entityID string) *Store {
	return &Store{entityID: entityID}
}

// List returns the full list of scheduler ids.
func List(ctx context.Context) ([]string, error) {
	query := datastore.NewQuery(stateEntityKind).KeysOnly(true)
	dst := []*datastore.Key{}
	if err := datastore.GetAll(ctx, query, &dst); err != nil {
		return nil, errors.Wrap(err, "unable to query for all scheduler keys")
	}

	ids := make([]string, 0, len(dst))
	for _, item := range dst {
		ids = append(ids, item.StringID())
	}
	return ids, nil
}

// Delete deletes the store for the given entity.
func Delete(ctx context.Context, entityID string) error {
	e := datastoreEntity{
		QSPoolID: entityID,
	}
	if ReadOnlyDatastore {
		logging.Errorf(ctx, "Aborting datastore.Delete, writes are forbidden")
		return ErrReadOnlyDatastore
	}
	return datastore.Delete(ctx, &e)
}

// Save persists the given SchdulerPool to datastore.
func (s *Store) Save(ctx context.Context, q *types.QScheduler) error {
	var sd, sdz, rd []byte
	var err error
	if sd, err = proto.Marshal(q.Scheduler.ToProto()); err != nil {
		e := errors.Wrap(err, "unable to marshal Scheduler")
		return status.Error(codes.Internal, e.Error())
	}
	if sdz, err = zlCompress(sd); err != nil {
		e := errors.Wrap(err, "unable to compress Scheduler")
		return status.Error(codes.Internal, e.Error())
	}

	if rd, err = proto.Marshal(q.Reconciler.ToProto()); err != nil {
		e := errors.Wrap(err, "unable to marshal Reconciler")
		return status.Error(codes.Internal, e.Error())
	}

	entity := &datastoreEntity{
		QSPoolID:        s.entityID,
		SchedulerDataZL: sdz,
		ReconcilerData:  rd,
		Generation:      q.Generation + 1,
	}

	logging.Infof(ctx, "attempting to Put datastore entitiy for pool %s "+
		"with (Scheduler(zip), Reconciler) size of (%d, %d) bytes",
		entity.QSPoolID, len(entity.SchedulerDataZL), len(entity.ReconcilerData))

	if ReadOnlyDatastore {
		logging.Errorf(ctx, "Aborting datastore.Put, writes are forbidden")
		return status.Error(codes.Internal, ErrReadOnlyDatastore.Error())
	}

	if err := datastore.Put(ctx, entity); err != nil {
		e := errors.Wrap(err, "unable to Put scheduler state")
		return status.Error(codes.Internal, e.Error())
	}

	return nil
}

// Load loads the SchedulerPool with the given id from datastore and returns it.
func (s *Store) Load(ctx context.Context) (*types.QScheduler, error) {
	dst := &datastoreEntity{QSPoolID: s.entityID}
	if err := datastore.Get(ctx, dst); err != nil {
		e := errors.Wrap(err, "unable to get state entity")
		return nil, status.Error(codes.NotFound, e.Error())
	}

	if dst.UseStateNodes {
		return loadNodes(ctx, dst.Generation, dst.StateNodeIDs)
	}

	r := new(protos.Reconciler)
	sp := new(protos.Scheduler)
	if err := proto.Unmarshal(dst.ReconcilerData, r); err != nil {
		return nil, errors.Wrap(err, "unable to unmarshal Reconciler")
	}

	schedulerData, err := zlDecompress(dst.SchedulerDataZL)
	if err != nil {
		return nil, errors.Wrap(err, "unable to decompress Scheduler")
	}

	if err := proto.Unmarshal(schedulerData, sp); err != nil {
		return nil, errors.Wrap(err, "unable to unmarshal Scheduler")
	}

	recordProtoSize(ctx, len(dst.ReconcilerData), dst.QSPoolID, "reconciler")
	recordProtoSize(ctx, len(dst.SchedulerDataZL), dst.QSPoolID, "scheduler_zlib")

	sched := scheduler.NewFromProto(sp)
	recordStateGaugeMetrics(ctx, sched, s.entityID)

	return &types.QScheduler{
		SchedulerID: dst.QSPoolID,
		Reconciler:  reconciler.NewFromProto(r),
		Scheduler:   sched,
		Generation:  dst.Generation,
	}, nil
}

// RunOperationInTransaction runs the given operation in a transaction on this store.
func (s *Store) RunOperationInTransaction(ctx context.Context, op types.Operation) error {
	e := newMetricsBuffer(s.entityID)
	if err := datastore.RunInTransaction(ctx, operationRunner(op, s, e), nil); err != nil {
		return err
	}
	return e.flushToTsMon(ctx)
}

const stateEntityKind = "qschedulerStateEntity"

// datastoreEntity is the datastore entity used to store a pointer to the state
// entities for a given qscheduler pool. This entity is updated transactionally.
//
// Note: For legacy reasons, this entity also contains fields related to state
// data itself; these will be unused once store is fully migrated to graph
type datastoreEntity struct {
	_kind string `gae:"$kind,qschedulerStateEntity"`

	QSPoolID string `gae:"$id"`

	// Deprecated, do not use.
	SchedulerData []byte `gae:",noindex"`

	// SchedulerDataZL is the the qslib/scheduler.Scheduler object serialized to
	// protobuf binary format and then zlib-compressed.
	//
	// TODO(akeshet): Deprecate this field once store is migrated to use graph
	// entities.
	SchedulerDataZL []byte `gae:",noindex"`

	// ReconcilerData is the qslib/reconciler.State object serialized to protobuf
	// binary format.
	//
	// TODO(akeshet): Deprecate this field once store is migrated to use graph
	// entities.
	ReconcilerData []byte `gae:",noindex"`

	// ConfigData deprecated; field exists only for backward compatibility with
	// previously serialized datastore entities.
	ConfigData []byte `gae:",noindex"`

	// Generation is a counter that is incremented each time the datastoreEntity
	// is written.
	Generation int64 `gae:",noindex"`

	// StateNodeIDs is a list of state node IDs that hold the serialized state.
	StateNodeIDs []string `gae:",noindex"`

	// UseStateNodes indicates whether state data should be read from state nodes,
	// or from the data stored in datastoreEntity; this will be used for
	// migration purposes.
	UseStateNodes bool `gae:",noindex"`
}

// stateNode is the datastore entity used to represent the parent of a
// collection of children; the children in turn store shards of the state.
//
// stateNode entities are append-only, and never modified.
//
// TODO(akeshet): Add a cleanup mechanism that removes stale graph entities.
type stateNode struct {
	_kind string `gae:"$kind,stateNode"`

	// ID is a globally unique ID for this entity. Entities are append-only.
	ID string `gae:"$id"`

	// Timestamp is the time at which this entity was written. It is an indexed
	// field, used to enable cleanup of stale entities.
	Timestamp time.Time `gae:"$timestamp"`

	// QSchedulerPoolStateDataShard contains this node's shard of the proto-
	// serialized QSchedulerPoolState.
	QSchedulerPoolStateDataShard []byte `gae:",noindex"`
}

// writeNodes writes the given state to as many stateNodes as necessary, and returns
// their IDs.
func writeNodes(ctx context.Context, state *qproto.QSchedulerPoolState, timestamp time.Time) ([]string, error) {
	bytes, err := proto.Marshal(state)
	if err != nil {
		return nil, err
	}

	// TODO(akeshet): Tune this for a good balance between staying safely below
	// upper limit and using fewer shards.
	maxBytes := 900000
	var shards [][]byte
	for offset := 0; offset < len(bytes); offset += maxBytes {
		start := offset
		end := start + maxBytes
		if end > len(bytes) {
			end = len(bytes)
		}
		shards = append(shards, bytes[start:end])
	}

	nodes := make([]interface{}, len(shards))
	IDs := make([]string, len(shards))
	for i, shard := range shards {
		ID := uuid.New().String()
		node := &stateNode{
			ID:                           ID,
			Timestamp:                    timestamp,
			QSchedulerPoolStateDataShard: shard,
		}

		nodes[i] = node
		IDs[i] = ID
	}

	if err := datastore.Put(ctx, nodes...); err != nil {
		return nil, err
	}

	return IDs, nil
}

func loadNodes(ctx context.Context, generation int64, nodeIDs []string) (*types.QScheduler, error) {
	nodes := make([]interface{}, len(nodeIDs))
	for i, ID := range nodeIDs {
		nodes[i] = &stateNode{ID: ID}
	}

	if err := datastore.Get(ctx, nodes...); err != nil {
		return nil, err
	}

	var buffer bytes.Buffer
	for _, n := range nodes {
		node, ok := n.(*stateNode)
		if !ok {
			return nil, errors.New("load nodes: unexpected node type")
		}

		if _, err := buffer.Write(node.QSchedulerPoolStateDataShard); err != nil {
			return nil, errors.Wrap(err, "load nodes")
		}
	}

	state := qproto.QSchedulerPoolState{}
	if err := proto.Unmarshal(buffer.Bytes(), &state); err != nil {
		return nil, err
	}

	return &types.QScheduler{
		Generation: generation,
		Reconciler: reconciler.NewFromProto(state.Reconciler),
		Scheduler: scheduler.NewFromProto(state.Scheduler),
	}, nil
}

// operationRunner returns a read-modify-write function for an operation.
//
// The returned function is suitable to be used with datastore.RunInTransaction.
func operationRunner(op types.Operation, store *Store, e *metricsBuffer) func(context.Context) error {
	return func(ctx context.Context) error {
		e.reset()

		sp, err := store.Load(ctx)
		if err != nil {
			return err
		}

		if err = op(ctx, sp, e); err != nil {
			return err
		}

		if err := store.Save(ctx, sp); err != nil {
			return err
		}

		return e.flushToBQ(ctx)
	}
}

func zlCompress(input []byte) ([]byte, error) {
	buffer := &bytes.Buffer{}
	gzWriter := zlib.NewWriter(buffer)

	if _, err := gzWriter.Write(input); err != nil {
		return nil, errors.Wrap(err, "zlCompress")
	}
	if err := gzWriter.Close(); err != nil {
		return nil, errors.Wrap(err, "zlCompress")
	}

	return buffer.Bytes(), nil
}

func zlDecompress(input []byte) ([]byte, error) {
	gzReader, err := zlib.NewReader(bytes.NewReader(input))
	if err != nil {
		return nil, errors.Wrap(err, "zlDecompress")
	}
	defer gzReader.Close()

	output, err := ioutil.ReadAll(gzReader)
	if err != nil {
		return nil, errors.Wrap(err, "zlDecompress")
	}
	return output, nil
}
