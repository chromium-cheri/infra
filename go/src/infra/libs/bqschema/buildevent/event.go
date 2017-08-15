// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package buildevent defines a BigQuery schema to use for representing Infra
// build events.
package buildevent

import (
	pb "infra/libs/bqschema/tabledef"
)

// LegacyCompletedBuildTable defines the BigQuery table to use for
// LegacyCompletedBuild schema.
var LegacyCompletedBuildTable = pb.TableDef{
	DatasetId:                  "infra.builds",
	TableId:                    "legacy-completed-builds",
	Name:                       "Legacy completed builds",
	Description:                "Record of legacy completed build records.",
	PartitionTable:             true,
	PartitionExpirationSeconds: 0,
}

// LegacyCompletedBuild is a BigQuery schema structure that can be used to
// define a build event.
//
// This is "legacy" because it mirrors the structure of BuildBot events. These
// events do not take advantage of the organizational and metadata capabilities
// that BigQuery offers. A new, non-legacy table is planned which will initially
// coexist with and ultimately deprecate this table.
//
// Fields with either information we cannot access or that are not used in
// current monitoring have been removed.
//
// TODO: Deprecate this in favor of a rich BigQuery schema.
type LegacyCompletedBuild struct {
	Master              string         `bigquery:"master" bqexport:"opt"`
	Builder             string         `bigquery:"builder" bqexport:"opt"`
	BuildNumber         int32          `bigquery:"build_number" bqexport:"opt"`
	BuildSchedMsec      int64          `bigquery:"build_sched_msec" bqexport:"opt"`
	BuildStartedMsec    int64          `bigquery:"build_started_msec" bqexport:"opt"`
	BuildFinishedMsec   int64          `bigquery:"build_finished_msec" bqexport:"opt"`
	HostName            string         `bigquery:"host_name" bqexport:"opt"`
	Result              LegacyResult   `bigquery:"result" bqexport:"opt"`
	QueueDurationS      float32        `bigquery:"queue_duration_s" bqexport:"opt"`
	ExecutionDurationS  float32        `bigquery:"execution_duration_s" bqexport:"opt"`
	TotalDurationS      float32        `bigquery:"total_duration_s" bqexport:"opt"`
	ExtraResultCode     string         `bigquery:"extra_result_code" bqexport:"opt"`
	PatchURL            string         `bigquery:"patch_url" bqexport:"opt"`
	Category            LegacyCategory `bigquery:"category" bqexport:"opt"`
	BBucketID           int64          `bigquery:"bbucket_id" bqexport:"opt"`
	BBucketUserAgent    string         `bigquery:"bbucket_user_agent" bqexport:"opt"`
	HeadRevisionGitHash string         `bigquery:"head_revision_git_hash" bqexport:"opt"`
	HeadRevisionBranch  string         `bigquery:"head_revision_branch" bqexport:"opt"`

	Swarming *SwarmingInfo `bigquery:"swarming" bqexport:"opt"`
}

type SwarmingInfo struct {
	Host  string `bigquery:"host"`
	RunID string `bigquery:"run_id"`
}

type LegacyResult string

const (
	UNKNOWN       LegacyResult = ""
	SUCCESS                    = "SUCCESS"
	FAILURE                    = "FAILURE"
	INFRA_FAILURE              = "INFRA_FAILURE"
	WARNING                    = "WARNING"
	SKIPPED                    = "SKIPPED"
	RETRY                      = "RETRY"
)

type LegacyCategory string

const (
	CATEGORY_UNKNOWN         LegacyCategory = ""
	CATEGORY_CQ                             = "CQ"
	CATEGORY_CQ_EXPERIMENTAL                = "CQ_EXPERIMENTAL"
	CATEGORY_GIT_CL_TRY                     = "GIT_CL_TRY"
)
