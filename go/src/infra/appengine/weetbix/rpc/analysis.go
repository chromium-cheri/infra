// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package rpc

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/spanner"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/server/span"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/iterator"
	"google.golang.org/protobuf/types/known/timestamppb"

	"infra/appengine/weetbix/internal/bqutil"
	"infra/appengine/weetbix/internal/config"
	spanutil "infra/appengine/weetbix/internal/span"
	pb "infra/appengine/weetbix/proto/v1"
)

// ProjectNotExistsErr is returned if the dataset for the given project
// does not exist.
var ProjectNotExistsErr = errors.New("project does not exist in Weetbix or clustered failures are not yet available")

type analysisServer struct {
	bq *bigquery.Client
}

func NewAnalysisServer(ctx context.Context, gcpProject string) (*pb.DecoratedAnalysis, error) {
	client, err := bqutil.Client(ctx, gcpProject)
	if err != nil {
		return nil, err
	}
	return &pb.DecoratedAnalysis{
		Prelude: checkAllowedPrelude,
		Service: &analysisServer{
			bq: client,
		},
		Postlude: gRPCifyAndLogPostlude,
	}, nil
}

func (s *analysisServer) FirstFailures(ctx context.Context, request *pb.FirstFailuresRequest) (*pb.FirstFailuresResponse, error) {
	_, err := config.Project(ctx, request.Project)
	if err != nil {
		return nil, errors.Annotate(err, "fetching project config for %s", request.Project).Err()
	}
	bqResults, err := s.ReadFirstVariantFailures(ctx, request.Project, request.ClusterAlgorithm, request.ClusterId)

	variants := []*pb.FirstVariantFailures{}
	for _, bqResult := range bqResults {
		nearbyRuns, err := queryNearbyRuns(ctx, request.Project, bqResult.Realm, bqResult.TestId, bqResult.VariantHash, bqResult.Invocations[0].PartitionTime, bqResult.Invocations[len(bqResult.Invocations)-1].PartitionTime)
		if err != nil {
			return nil, errors.Annotate(err, "unable to get nearby runs for %s/%s/%s", request.Project, bqResult.TestId, bqResult.VariantHash).Err()
		}

		invocations := map[string]*pb.Invocation{}
		for _, run := range nearbyRuns {
			inv, ok := invocations[run.InvocationID]
			if !ok {
				inv = &pb.Invocation{
					InvocationId: run.InvocationID,
					CreationTime: timestamppb.New(run.PartitionTime),
				}
				if run.CommitPosition.Valid {
					inv.CommitPosition = run.CommitPosition.Int64
				}
				invocations[run.InvocationID] = inv
			}
			inv.TotalResults += 1
			if run.IsUnexpected.Valid && run.IsUnexpected.Bool {
				inv.FailingResults += 1
			}
		}
		for _, bqInv := range bqResult.Invocations {
			inv, ok := invocations[bqInv.InvocationId]
			if ok {
				inv.FailingResultsInCluster = int32(bqInv.NumFailures)
			} else {
				// There is no spanner data for this invocation, fill it in as best we can.
				invocations[bqInv.InvocationId] = &pb.Invocation{
					InvocationId:            bqInv.InvocationId,
					CreationTime:            timestamppb.New(bqInv.PartitionTime),
					FailingResultsInCluster: int32(bqInv.NumFailures),
					TotalResults:            int32(bqInv.TotalResults),
				}
			}
		}
		// add cluster failure information
		invSlice := make([]*pb.Invocation, 0, len(invocations))
		for _, i := range invocations {
			invSlice = append(invSlice, i)
		}
		sort.Slice(invSlice, func(i, j int) bool {
			return invSlice[i].CreationTime.AsTime().Before(invSlice[j].CreationTime.AsTime())
		})
		variant := &pb.FirstVariantFailures{
			TestId:           bqResult.TestId,
			Realm:            bqResult.Realm,
			VariantHash:      bqResult.VariantHash,
			Variant:          toVariantPB(bqResult.Variant),
			FirstFailureTime: timestamppb.New(bqResult.Invocations[0].PartitionTime),
			Invocations:      invSlice,
		}
		variants = append(variants, variant)
	}
	return &pb.FirstFailuresResponse{
		Variants: variants,
	}, nil
}

func toVariantPB(pairs []KeyValuePair) *pb.Variant {
	variant := &pb.Variant{Def: make(map[string]string, len(pairs))}
	for _, pair := range pairs {
		variant.Def[pair.Key] = pair.Value
	}
	return variant
}

type firstFailuresBQResult struct {
	TestId            string
	Realm             string
	VariantHash       string
	Variant           []KeyValuePair
	Invocations       []BQResultInvocation
	LatestFailureTime time.Time
}

type KeyValuePair struct {
	Key   string
	Value string
}

type BQResultInvocation struct {
	InvocationId  string
	PartitionTime time.Time
	NumFailures   int64
	TotalResults  int64
}

func (s *analysisServer) ReadFirstVariantFailures(ctx context.Context, project, clusterAlgorithm, clusterId string) ([]*firstFailuresBQResult, error) {
	dataset, err := bqutil.DatasetForProject(project)
	if err != nil {
		return nil, errors.Annotate(err, "getting dataset").Err()
	}

	q := s.bq.Query(`
		WITH failures AS (
			SELECT
				test_id,
				realm,
				variant_hash,
				ingested_invocation_id,
				partition_time,
				count(1) as num_failures,
				ANY_VALUE(ingested_invocation_result_count) as total_results,
				ANY_VALUE(variant) as variant
			FROM
				clustered_failures
			WHERE
				cluster_algorithm = @clusterAlgorithm AND cluster_id = @clusterId
			GROUP BY 1, 2, 3, 4, 5)
		SELECT
			test_id AS TestId,
			realm AS Realm,
			variant_hash AS VariantHash,
			ANY_VALUE(variant) AS Variant,
			ARRAY_AGG(struct(ingested_invocation_id as InvocationID, partition_time as PartitionTime, num_failures as NumFailures, total_results as TotalResults) ORDER BY partition_time ASC LIMIT	50) AS Invocations,
			MAX(partition_time) as LatestFailureTime
		FROM
			failures
		GROUP BY 1, 2, 3
	`)
	q.DefaultDatasetID = dataset

	params := []bigquery.QueryParameter{
		{
			Name:  "clusterAlgorithm",
			Value: clusterAlgorithm,
		},
		{
			Name:  "clusterId",
			Value: clusterId,
		},
	}
	q.Parameters = params

	job, err := q.Run(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "querying cluster first failures").Err()
	}
	it, err := job.Read(ctx)
	if err != nil {
		return nil, handleJobReadError(err)
	}
	bqResults := []*firstFailuresBQResult{}
	for {
		row := &firstFailuresBQResult{}
		err := it.Next(row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, errors.Annotate(err, "obtain next cluster variant row").Err()
		}
		// We only want to analyze variants that are still failing in the last 7 days.
		if !row.LatestFailureTime.After(time.Now().Add(-7 * 24 * time.Hour)) {
			continue
		}
		// We only want results up to 3 days after the first failure.  Some low incidence flakes
		// can otherwise return > 10,000 passing results to get to 50 failures.
		startTime := row.Invocations[0].PartitionTime
		cutoffTme := startTime.Add(3 * 24 * time.Hour)
		toKeep := make([]BQResultInvocation, 0, len(row.Invocations))
		for _, inv := range row.Invocations {
			if inv.PartitionTime.After(cutoffTme) {
				break
			}
			toKeep = append(toKeep, inv)
		}
		row.Invocations = toKeep
		bqResults = append(bqResults, row)
	}

	return bqResults, nil
}

func handleJobReadError(err error) error {
	switch e := err.(type) {
	case *googleapi.Error:
		if e.Code == 404 {
			return ProjectNotExistsErr
		}
	}
	return errors.Annotate(err, "obtain result iterator").Err()
}

type NearbyRun struct {
	InvocationID   string
	IsUnexpected   spanner.NullBool
	RunIndex       int64
	ResultIndex    int64
	Status         int64
	PartitionTime  time.Time
	CommitPosition spanner.NullInt64
}

var stopReadingRows = errors.New("placeholder error to exit spanner row iterator early")

func queryNearbyRuns(ctx context.Context, project, realm, testID, variantHash string, firstFailureTime, latestFailureTime time.Time) ([]*NearbyRun, error) {
	realmParts := strings.Split(realm, ":")
	if len(realmParts) < 2 {
		return nil, errors.New(fmt.Sprintf("invalid realm value, expected project:subrealm, got %q", realm))
	}
	subRealm := realmParts[1]
	query := `SELECT
	IngestedInvocationId, IsUnexpected, RunIndex, ResultIndex, Status, PartitionTime, CommitPosition
  FROM
	TestResults
  WHERE
	Project = @project
	AND TestId = @testId
	AND VariantHash = @variantHash
	AND PartitionTime <= @endTime
	AND PartitionTime > @startTime
	AND SubRealm = @subRealm
  ORDER BY PartitionTime DESC`

	params := map[string]interface{}{
		"project":     project,
		"subRealm":    subRealm,
		"testId":      testID,
		"variantHash": variantHash,
		"startTime":   firstFailureTime.Add(-12 * time.Hour),
		"endTime":     latestFailureTime,
	}

	stmt := spanner.NewStatement(query)
	stmt.Params = params

	var b spanutil.Buffer
	runs := []*NearbyRun{}
	numBefore := 0
	err := span.Query(span.Single(ctx), stmt).Do(func(row *spanner.Row) error {
		run := &NearbyRun{}
		err := b.FromSpanner(
			row,
			&run.InvocationID,
			&run.IsUnexpected,
			&run.RunIndex,
			&run.ResultIndex,
			&run.Status,
			&run.PartitionTime,
			&run.CommitPosition,
		)
		if err != nil {
			return err
		}
		if run.PartitionTime.Before(firstFailureTime) {
			numBefore += 1
		}
		runs = append(runs, run)
		if numBefore >= 10 {
			return stopReadingRows
		}
		return nil
	})
	if err != nil && err != stopReadingRows {
		return runs, err
	}
	return runs, nil
}
