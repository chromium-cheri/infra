// Copyright 2021 The Chromium Authors.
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

package model

import (
	"time"

	"cloud.google.com/go/datastore"
)

// Stub for
// https://source.chromium.org/chromium/chromium/src/+/master:third_party/catapult/dashboard/dashboard/models/subscription.py
// Currently defined as interface{} since it's curretnly unused.
type Subscription interface{}

type Issue struct {
	IssueId   int64  `datastore:"issue_id"`
	ProjectId string `datastore:"project_id"`
}

// Definition of an Anomaly model.
// This is a golang copy of a corresponding type from python codebase:
// https://source.chromium.org/chromium/chromium/src/+/master:third_party/catapult/dashboard/dashboard/models/anomaly.py
type Anomaly struct {
	Id *datastore.Key `datastore:"-"`

	InternalOnly           bool             `datastore:"internal_only"`
	Timestamp              time.Time        `datastore:"timestamp"`
	Groups                 []*datastore.Key `datastore:"groups"`
	Issues                 []*Issue         `datastore:"issues"`
	State                  string           `datastore:"state"`
	Subscriptions          []Subscription   `datastore:"subscriptions"`
	SubscriptionNames      []string         `datastore:"subscription_names"`
	MatchingSubscription   Subscription     `datastore:"matching_subscription"`
	AnomalyConfig          []byte           `datastore:"anomaly_config"`
	Test                   *datastore.Key   `datastore:"test"`
	Statistic              string           `datastore:"statistic"`
	StartRevision          int64            `datastore:"start_revision"`
	EndRevision            int64            `datastore:"end_revision"`
	DisplayStart           int64            `datastore:"display_start,noindex"`
	DisplayEnd             int64            `datastore:"display_end,noindex"`
	Ownership              []byte           `datastore:"ownership"`
	AlertGrouping          []string         `datastore:"alert_grouping,noindex"`
	SegmentSizeBefore      int64            `datastore:"segment_size_before,noindex"`
	SegmentSizeAfter       int64            `datastore:"segment_size_after,noindex"`
	MedianBeforeAnomaly    float64          `datastore:"median_before_anomaly,noindex"`
	MedianAfterAnomaly     float64          `datastore:"median_after_anomaly,noindex"`
	StdDevBeforeAnomaly    float64          `datastore:"std_dev_before_anomaly,noindex"`
	WindowEndRevision      int64            `datastore:"window_end_revision,noindex"`
	TStatistic             float64          `datastore:"t_statistic,noindex"`
	DegreesOfFreedom       float64          `datastore:"degrees_of_freedom,noindex"`
	PValue                 float64          `datastore:"p_value,noindex"`
	IsImprovement          bool             `datastore:"is_improvement"`
	Recovered              bool             `datastore:"recovered"`
	RefTest                *datastore.Key   `datastore:"ref_test,noindex"`
	Units                  string           `datastore:"units,noindex"`
	RecipeBisects          []*datastore.Key `datastore:"recipe_bisects,noindex"`
	PinpointBisects        []string         `datastore:"pinpoint_bisects,noindex"`
	EarliestInputTimestamp time.Time        `datastore:"earliest_input_timestamp"`
	LatestInputTimestamp   time.Time        `datastore:"latest_input_timestamp"`

	// Deprecated properties:
	BugId     int64  `datastore:"bug_id"`
	ProjectId string `datastore:"project_id"`
}
