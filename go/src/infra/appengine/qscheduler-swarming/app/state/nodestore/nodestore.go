// Package nodestore implements a datastore-backed persistent store of qscheduler
// state, that shards state over as many entities as necessary to stay under datastore's
// single-entity size limit, and uses an in-memory cache to avoid unnecessary
// datastore reads.
package nodestore

import (
	"bytes"
	"context"
	"sync"
	"time"

	"github.com/golang/protobuf/proto"
	"github.com/google/uuid"
	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"

	"infra/appengine/qscheduler-swarming/app/state/nodestore/internal/blob"
	"infra/appengine/qscheduler-swarming/app/state/types"
	"infra/qscheduler/qslib/reconciler"
	"infra/qscheduler/qslib/scheduler"
)

var errWrongGeneration = errors.New("wrong generation")

// Operator describes an interface that NodeStore will use for for mutating a
// quotascheduler's state, any persisting any side-effects.
//
// NodeStore will not call any methods of an Operator concurrently.
type Operator interface {
	// Modify is called to modify a quotascheduler state; this should cause any
	// side effects, and it may be called more than once.
	Modify(context.Context, *types.QScheduler) error

	// Commit may called within a datastore transaction, after a successful
	// call to Modify. Commit should be used to persist any transactional
	// side effects of Modify (such as emitting tasks to a task queue).
	Commit(context.Context) error

	// Finish may be called, at most once, after a successful call to Commit.
	// This will be called outside of any transactions, and should be used
	// for non-transactional at-most-once side effects, such as incrementing
	// ts_mon counters.
	Finish(context.Context)
}

// NodeStore is a persistent store for an individual quotascheduler state.
//
// All methods are concurrency-safe.
type NodeStore struct {
	qsPoolID string

	cacheLock        sync.RWMutex
	cachedState      *blob.QSchedulerPoolState
	cachedGeneration int64
}

// Run runs the given operator.
func (n *NodeStore) Run(ctx context.Context, o Operator) error {
	state, generation := n.getCached()
	_ = generation
	// Fast path; use in-memory cache to avoid reading state from datastore.
	if state != nil {
		err := n.tryRun(ctx, o, state, generation)
		switch {
		case err == nil:
			o.Finish(ctx)
			return nil
		case errors.Contains(err, errWrongGeneration):
			// In-memory cache was wrong generation; try slow path.
		default:
			return errors.Annotate(err, "nodestore Run").Err()
		}
	}

	// Slow path; read full state from datastore.
	state, generation, err := n.loadState(ctx)
	if err != nil {
		return errors.Annotate(err, "nodestore Run").Err()
	}
	err = n.tryRun(ctx, o, state, generation)
	if err != nil {
		return errors.Annotate(err, "nodestore Run").Err()
	}

	return nil
}

func (n *NodeStore) tryRun(ctx context.Context, o Operator, state *blob.QSchedulerPoolState, generation int64) error {
	timestamp := time.Now()
	q := &types.QScheduler{
		SchedulerID: n.qsPoolID,
		Reconciler:  reconciler.NewFromProto(state.Reconciler),
		Scheduler:   scheduler.NewFromProto(state.Scheduler),
	}
	if err := o.Modify(ctx, q); err != nil {
		return errors.Annotate(err, "nodestore try").Err()
	}
	p := &blob.QSchedulerPoolState{
		Reconciler: q.Reconciler.ToProto(),
		Scheduler:  q.Scheduler.ToProto(),
	}
	IDs, err := writeNodes(ctx, p, timestamp)
	_ = IDs
	if err != nil {
		return errors.Annotate(err, "nodestore try").Err()
	}

	err = datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		record := &stateRecord{PoolID: n.qsPoolID}
		if err := datastore.Get(ctx, record); err != nil {
			return err
		}

		if record.Generation != generation {
			// In-memory cache was wrong generation; bail out and try
			// slow path below.
			return errWrongGeneration
		}

		outRecord := &stateRecord{
			PoolID:     n.qsPoolID,
			NodeIDs:    IDs,
			Generation: generation + 1,
			Timestamp:  timestamp,
		}
		if err := datastore.Put(ctx, outRecord); err != nil {
			return err
		}

		if err := o.Commit(ctx); err != nil {
			return err
		}

		n.setCached(p, generation+1)
		return nil
	}, nil)

	if err != nil {
		return errors.Annotate(err, "nodestore try").Err()
	}
	return nil
}

func (n *NodeStore) getCached() (*blob.QSchedulerPoolState, int64) {
	n.cacheLock.RLock()
	p := n.cachedState
	g := n.cachedGeneration
	n.cacheLock.RUnlock()
	return p, g
}

func (n *NodeStore) setCached(state *blob.QSchedulerPoolState, generation int64) {
	n.cacheLock.Lock()
	if generation > n.cachedGeneration {
		n.cachedGeneration = generation
		n.cachedState = state
	}
	n.cacheLock.Unlock()
}

// TODO(akeshet): wrap state, generation in a new struct to avoid a 3-item return here and
// simplify other code too.
func (n *NodeStore) loadState(ctx context.Context) (state *blob.QSchedulerPoolState, generation int64, err error) {
	record := &stateRecord{PoolID: n.qsPoolID}
	if err := datastore.Get(ctx, record); err != nil {
		return nil, 0, errors.Annotate(err, "nodestore load").Err()
	}

	state, err = loadNodes(ctx, record.NodeIDs)
	if err != nil {
		return nil, 0, errors.Annotate(err, "nodestore load").Err()
	}

	return state, record.Generation, nil
}

type stateRecord struct {
	_kind string `gae:"$kind,stateRecord"`

	// PoolID is the qs pool ID for this record.
	PoolID string `gae:"$id"`

	// Timestamp is the time at which this entity was written.
	Timestamp time.Time `gae:"$timestamp"`

	Generation int64 `gae:",noindex"`

	NodeIDs []string `gae:",noindex"`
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

// writeNodes writes the given state to as many nodes as necessary, and returns
// their IDs.
func writeNodes(ctx context.Context, state *blob.QSchedulerPoolState, timestamp time.Time) ([]string, error) {
	bytes, err := proto.Marshal(state)
	if err != nil {
		return nil, errors.Annotate(err, "write nodes").Err()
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
		return nil, errors.Annotate(err, "write nodes").Err()
	}

	return IDs, nil
}

// loadNodes loads state from the given set of nodes.
func loadNodes(ctx context.Context, nodeIDs []string) (*blob.QSchedulerPoolState, error) {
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
			return nil, errors.Annotate(err, "load nodes").Err()
		}
	}

	state := blob.QSchedulerPoolState{}
	if err := proto.Unmarshal(buffer.Bytes(), &state); err != nil {
		return nil, err
	}

	return &state, nil
}
