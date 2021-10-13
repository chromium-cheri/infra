package analysis

import (
	"context"
	"encoding/hex"
	"time"

	"infra/appengine/weetbix/internal/analysis/clusteredfailures"
	cpb "infra/appengine/weetbix/internal/clustering/proto"
	"infra/appengine/weetbix/internal/clustering/state"

	"cloud.google.com/go/bigquery"
)

// ClusteringHandler handles test result (re-)clustering events, to
// ensure analysis remains up-to-date.
type ClusteringHandler struct {
	clusteredFailures ClusteredFailuresClient
}

type ClusteredFailuresClient interface {
	Insert(ctx context.Context, entries []*clusteredfailures.Entry) error
}

// ClusterUpdates describes changes made to the clustering of a chunk.
type ClusterUpdates struct {
	// Project is the LUCI Project containing the chunk which is being
	// (re-)clustered.
	Project string
	// ChunkID is the identity of the chunk which is being (re-)clustered.
	ChunkID string
	// Updates describes how each failure in the cluster was (re)clustered.
	// It contains one entry for each failure in the cluster.
	Updates []*FailureClusterUpdate
}

type FailureClusterUpdate struct {
	TestResult       *cpb.Failure
	PreviousClusters []*state.ClusterRef
	NewClusters      []*state.ClusterRef
}

func NewClusteringHandler(cf ClusteredFailuresClient) *ClusteringHandler {
	return &ClusteringHandler{
		clusteredFailures: cf,
	}
}

// ClustersUpdated is called after a spanner transaction re-clustering test
// results has committed.
// commitTime is the spanner time the reclustering was committed.
//
// If this method fails, it will not be retried and data loss or inconsistency
// (in this method's BigQuery export) may occur. This could be improved in
// future with a two-stage apply process (journalling the BigQuery updates
// to be applied as part of the original transaction and retrying them at
// a later point if they do not succeed).
func (r *ClusteringHandler) ClustersUpdated(ctx context.Context, updates *ClusterUpdates, commitTime time.Time) error {
	rowUpdates := prepareDelta(updates, commitTime)
	return r.clusteredFailures.Insert(ctx, rowUpdates)
}

// prepareDelta prepares entries into the BigQuery clustered failures table in
// response to a reclustering.
func prepareDelta(updates *ClusterUpdates, commitTime time.Time) []*clusteredfailures.Entry {
	var result []*clusteredfailures.Entry
	for _, u := range updates.Updates {
		deleted := make(map[string]*state.ClusterRef)
		retained := make(map[string]*state.ClusterRef)
		new := make(map[string]*state.ClusterRef)

		previousHasBugCluster := false
		for _, pc := range u.PreviousClusters {
			deleted[pc.Key()] = pc
			if isBugCluster(pc) {
				previousHasBugCluster = true
			}
		}
		newHasBugCluster := false
		for _, nc := range u.NewClusters {
			key := nc.Key()
			if _, ok := deleted[key]; ok {
				delete(deleted, key)
				retained[key] = nc
			} else {
				new[key] = nc
			}
			if isBugCluster(nc) {
				newHasBugCluster = true
			}
		}
		// Create rows for deletions.
		for _, dc := range deleted {
			isIncluded := false
			isIncludedWithHighPriority := false
			row := entryFromUpdate(updates.Project, updates.ChunkID, dc, u.TestResult, isIncluded, isIncludedWithHighPriority, commitTime)
			result = append(result, row)
		}
		// Create rows for retained clusters for which inclusion was modified.
		for _, rc := range retained {
			isIncluded := true
			previousIncludedWithHighPriority := !previousHasBugCluster || isBugCluster(rc)
			newIncludedWithHighPriority := !newHasBugCluster || isBugCluster(rc)
			if previousIncludedWithHighPriority == newIncludedWithHighPriority {
				// The inclusion status of the test result in the cluster has not changed.
				// For efficiency, do not stream an update.
				continue
			}
			row := entryFromUpdate(updates.Project, updates.ChunkID, rc, u.TestResult, isIncluded, newIncludedWithHighPriority, commitTime)
			result = append(result, row)
		}
		// Create rows for new clusters.
		for _, nc := range new {
			isIncluded := true
			isIncludedWithHighPriority := !newHasBugCluster || isBugCluster(nc)
			row := entryFromUpdate(updates.Project, updates.ChunkID, nc, u.TestResult, isIncluded, isIncludedWithHighPriority, commitTime)
			result = append(result, row)
		}
	}
	return result
}

func isBugCluster(c *state.ClusterRef) bool {
	return false
}

func entryFromUpdate(project, chunkID string, cluster *state.ClusterRef, failure *cpb.Failure, included, includedWithHighPriority bool, commitTime time.Time) *clusteredfailures.Entry {
	entry := &clusteredfailures.Entry{
		Project:          project,
		ClusterAlgorithm: cluster.Algorithm,
		ClusterID:        hex.EncodeToString(cluster.ID),
		TestResultID:     failure.TestResultId,
		LastUpdated:      commitTime,

		PartitionTime: failure.PartitionTime.AsTime(),

		IsIncluded:                 included,
		IsIncludedWithHighPriority: includedWithHighPriority,

		ChunkID:    chunkID,
		ChunkIndex: failure.ChunkIndex,

		Realm:                     failure.Realm,
		TestID:                    failure.TestId,
		Variant:                   variantFromProto(failure.Variant),
		VariantHash:               failure.VariantHash,
		FailureReason:             failureReasonFromProto(failure.FailureReason),
		Component:                 failure.Component,
		StartTime:                 failure.StartTime.AsTime(),
		Duration:                  failure.Duration.AsDuration(),
		IsExonerated:              failure.IsExonerated,
		RootInvocationID:          failure.RootInvocationId,
		RootInvocationResultSeq:   failure.RootInvocationResultSeq,
		RootInvocationResultCount: failure.RootInvocationResultCount,
		IsRootInvocationBlocked:   failure.IsRootInvocationBlocked,
		TaskID:                    failure.TaskId,
		TaskResultSeq:             failure.TaskResultSeq,
		TaskResultCount:           failure.TaskResultCount,
		IsTaskBlocked:             failure.IsTaskBlocked,
		CQRunID:                   bigquery.NullString{},
	}
	if failure.CqId != "" {
		entry.CQRunID = bigquery.NullString{Valid: true, StringVal: failure.CqId}
	}
	return entry
}

func variantFromProto(v *cpb.Variant) []*clusteredfailures.Variant {
	var result []*clusteredfailures.Variant
	for k, v := range v.Def {
		result = append(result, &clusteredfailures.Variant{
			Key:   k,
			Value: v,
		})
	}
	return result
}

func failureReasonFromProto(fr *cpb.FailureReason) *clusteredfailures.FailureReason {
	if fr == nil {
		return nil
	}
	return &clusteredfailures.FailureReason{
		PrimaryErrorMessage: fr.PrimaryErrorMessage,
	}
}
