// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ingestion

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"infra/appengine/weetbix/internal/analysis"
	"infra/appengine/weetbix/internal/clustering/algorithms"
	cpb "infra/appengine/weetbix/internal/clustering/proto"
	"infra/appengine/weetbix/internal/clustering/state"

	rdbpb "go.chromium.org/luci/resultdb/proto/v1"
	"go.chromium.org/luci/server/span"
)

// Options represents parameters to the ingestion.
type Options struct {
	// Project is the LUCI Project for which ingestion is occuring.
	Project string
	// PartitionTime is the start of the retention period of test results
	// being ingested.
	PartitionTime time.Time
	// Realm is the LUCI Realm of the test results.
	Realm string
	// RootInvocationID is the identity of the root invocation being ingested.
	RootInvocationID string
	// CQRunID is the identity of the CQ run (if any) for which this ingestion
	// is occuring.
	CQRunID string
}

// Analysis represents the interface cluster analysis is expected to implement.
type Analysis interface {
	ClustersUpdated(ctx context.Context, updates *analysis.ClusterUpdates, commitTime time.Time) error
}

type ChunkStore interface {
	Put(ctx context.Context, project string, content *cpb.Chunk) (string, error)
	Get(ctx context.Context, project, objectID string) (*cpb.Chunk, error)
}

// ChunkSize is the number of test failures that are to appear in each chunk.
const ChunkSize = 1000

// Ingester handles the ingestion of test results for clustering.
type Ingester struct {
	chunkStore ChunkStore
	analysis   Analysis
}

// New initialises a new Ingester.
func New(cs ChunkStore, a Analysis) *Ingester {
	return &Ingester{
		chunkStore: cs,
		analysis:   a,
	}
}

// Ingest ingests test results for clustering.
func (i *Ingester) Ingest(ctx context.Context, opts Options, tvs []*rdbpb.TestVariant) error {
	failures := failuresFromTestVariants(opts, tvs)
	project := opts.Project

	chunks := chunk(failures)

	// For each chunk:
	// - Archive the test results.
	// - Cluster the failures.
	// - Write out the chunk state.
	// - Perform analysis.
	for p, chunk := range chunks {
		// Derive a chunkID deterministically from the ingested root invocation
		// ID and page number. In case of retry this avoids ingesting the same
		// data twice.
		id := chunkID(opts.RootInvocationID, p)

		readCtx := span.Single(ctx)
		_, err := state.Read(readCtx, project, id)
		if err != state.NotFound {
			if err == nil {
				// Chunk was already ingested as part of an earlier ingestion attempt.
				// Do not attempt to ingest again.
				continue
			}
			return err
		}

		// Upload the chunk. The objectID is randomly generated each time
		// so the actual insertion of the chunk will be atomic with the
		// ClusteringState row in Spanner.
		objectID, err := i.chunkStore.Put(ctx, project, chunk)
		if err != nil {
			return err
		}

		clustering := algorithms.Cluster(chunk.Failures)

		clusterState := &state.Entry{
			Project:           project,
			ChunkID:           id,
			PartitionTime:     opts.PartitionTime,
			ObjectID:          objectID,
			AlgorithmsVersion: algorithms.AlgorithmsVersion,
			RuleVersion:       clustering.RuleVersion,
			Clusters:          clustering.Clusters,
		}
		f := func(ctx context.Context) error {
			// Could fail due to data race if ingestion for this chunk was already
			// completed by a duplicate thread. This is OK.
			if err := state.Create(ctx, clusterState); err != nil {
				return err
			}
			return nil
		}
		commitTime, err := span.ReadWriteTransaction(ctx, f)
		if err != nil {
			return err
		}

		update := &analysis.ClusterUpdates{
			Project: project,
			ChunkID: id,
			Updates: prepareClusterUpdates(chunk, clustering),
		}
		if err := i.analysis.ClustersUpdated(ctx, update, commitTime); err != nil {
			return err
		}
	}
	return nil
}

func prepareClusterUpdates(chunk *cpb.Chunk, clusterResults *algorithms.ClusterResults) []*analysis.FailureClusterUpdate {
	var updates []*analysis.FailureClusterUpdate
	for i, testResult := range chunk.Failures {
		update := &analysis.FailureClusterUpdate{
			TestResult:  testResult,
			NewClusters: clusterResults.Clusters[i],
		}
		updates = append(updates, update)
	}
	return updates
}

// chunk determinisitically divides the specified failures into chunks.
func chunk(failures []*cpb.Failure) []*cpb.Chunk {
	var result []*cpb.Chunk
	pages := (len(failures) + (ChunkSize - 1)) / ChunkSize
	for p := 0; p < pages; p++ {
		start := p * ChunkSize
		end := start + ChunkSize
		if end > len(failures) {
			end = len(failures)
		}
		page := failures[start:end]

		for i, f := range page {
			f.ChunkIndex = int64(i)
		}

		c := &cpb.Chunk{
			Failures: page,
		}
		result = append(result, c)
	}
	return result
}

// chunkID generates an identifier for the chunk deterministically.
// The identifier will be 32 hexadecimal characters. Generated
// identifiers will be approximately evenly distributed through
// the keyspace.
func chunkID(rootInvocationID string, seq int) string {
	content := fmt.Sprintf("%q:%v", rootInvocationID, seq)
	sha256 := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sha256[:16])
}
