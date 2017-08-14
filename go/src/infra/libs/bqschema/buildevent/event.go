// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package buildevent defines a BigQuery schema to use for representing Infra
// build events.
package buildevent

import (
	pb "infra/libs/bqschema/tabledef"
)

var CompletedBuildTable = pb.TableDef{
	DatasetId:                  "dataset-id",
	Description:                "description",
	Name:                       "name",
	PartitionTable:             true,
	PartitionExpirationSeconds: 1024,
	TableId:                    "table-id",
}

// CompletedBuild is a BigQuery schema structure that can be used to define a build
// event.
type CompletedBuild struct {
	Master                  string    `bigquery:"master"`
	Builder                 string    `bigquery:"builder"`
	BuildNumber             int32     `bigquery:"build_number"`
	BuildSchedMsec          int64     `bigquery:"build_sched_msec"`
	BuildStartedMsec        int64     `bigquery:"build_started_msec"`
	BuildFinishedMsec       int64     `bigquery:"build_finished_msec"`
	HostName                string    `bigquery:"host_name"`
	Result                  Result    `bigquery:"result"`
	QueueDurationS          float32   `bigquery:"queue_duration_s"`
	ExecutionDurationS      float32   `bigquery:"execution_duration_s"`
	TotalDurationS          float32   `bigquery:"total_duration_s"`
	ExtraResultCode         string    `bigquery:"extra_result_code"`
	PatchURL                string    `bigquery:"patch_url"`
	Category                Category  `bigquery:"category"`
	Project                 string    `bigquery:"project"`
	GomaRevision            string    `bigquery:"goma_revision"`
	GomaError               GomaError `bigquery:"goma_error"`
	GomaCrashReportID       string    `bigquery:"goma_crash_report_id"`
	BBucketID               int64     `bigquery:"bbucket_id"`
	BBucketUserAgent        string    `bigquery:"bbucket_user_agent"`
	RevisionSourceURL       string    `bigquery:"revision_source_url"`
	RevisionDirty           bool      `bigquery:"revision_dirty"`
	RevisionVersion         string    `bigquery:"revision_version"`
	RevisionGitHash         string    `bigquery:"revision_git_hash"`
	RevisionSVNRevision     int32     `bigquery:"revision_svn_revision"`
	RevisionBranch          string    `bigquery:"revision_branch"`
	HeadRevisionSourceURL   string    `bigquery:"head_revision_source_url"`
	HeadRevisionDirty       bool      `bigquery:"head_revision_dirty"`
	HeadRevisionVersion     string    `bigquery:"head_revision_version"`
	HeadRevisionGitHash     string    `bigquery:"head_revision_git_hash"`
	HeadRevisionSVNRevision int32     `bigquery:"head_revision_svn_revision"`
	HeadRevisionBranch      string    `bigquery:"head_revision_branch"`
	FailType                FailType  `bigquery:"fail_type" bqexport:"opt"`
}

type Result int

const (
	UNKNOWN       Result = 0
	SUCCESS              = 1
	FAILURE              = 2
	INFRA_FAILURE        = 3
	WARNING              = 4
	SKIPPED              = 5
	RETRY                = 6
)

type Category int

const (
	CATEGORY_UNKNOWN         Category = 0
	CATEGORY_CQ                       = 1
	CATEGORY_CQ_EXPERIMENTAL          = 2
	CATEGORY_GIT_CL_TRY               = 3
)

type GomaError int

const (
	GOMA_ERROR_OK        GomaError = 0
	GOMA_ERROR_UNKNOWN             = 1
	GOMA_ERROR_CRASHED             = 2
	GOMA_ERROR_LOG_FATAL           = 3
)

type FailType int

const (
	FAIL_TYPE_UNKNOWN FailType = 0
	FAIL_TYPE_INFRA            = 1
	FAIL_TYPE_COMPILE          = 2
	FAIL_TYPE_TEST             = 3
	FAIL_TYPE_INVALID          = 4
	FAIL_TYPE_PATCH            = 5
)
