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

package datastore_dao

import (
	"time"

	"go.chromium.org/luci/gae/service/datastore"
)

// Stub for
// https://source.chromium.org/chromium/chromium/src/+/master:third_party/catapult/dashboard/dashboard/models/subscription.py
// Currently defined as []byte since it's curretnly unused.
type Subscription []byte

type Issue struct {
	IssueId   int64  `gae:"issue_id"`
	ProjectId string `gae:"project_id"`
}

type AnomalyDeprecatedProperties struct {
	BugId     int64  `gae:"bug_id"`
	ProjectId string `gae:"project_id"`
}

// Definition of an Anomaly model.
// This is a golang copy of a corresponding type from python codebase:
// https://source.chromium.org/chromium/chromium/src/+/master:third_party/catapult/dashboard/dashboard/models/anomaly.py
type Anomaly struct {
	ID *datastore.Key `gae:"$key"`

	AnomalyDeprecatedProperties
	// Properties that are in the original schema, but not added to this one.
	// Will be carried around without changes. If you need to use one of these
	// fields - add it to the schema.
	Expando datastore.PropertyMap `gae:",extra"`

	InternalOnly           bool             `gae:"internal_only"`
	Timestamp              time.Time        `gae:"timestamp"`
	Groups                 []*datastore.Key `gae:"groups"`
	Issues                 []Issue          `gae:"issues"`
	State                  string           `gae:"state"`
	Subscriptions          []Subscription   `gae:"subscriptions"`
	SubscriptionNames      []string         `gae:"subscription_names"`
	MatchingSubscription   Subscription     `gae:"matching_subscription"`
	AnomalyConfig          []byte           `gae:"anomaly_config"`
	Test                   *datastore.Key   `gae:"test"`
	Statistic              string           `gae:"statistic"`
	StartRevision          int64            `gae:"start_revision"`
	EndRevision            int64            `gae:"end_revision"`
	DisplayStart           int64            `gae:"display_start,noindex"`
	DisplayEnd             int64            `gae:"display_end,noindex"`
	Ownership              []byte           `gae:"ownership"`
	AlertGrouping          []string         `gae:"alert_grouping,noindex"`
	SegmentSizeBefore      int64            `gae:"segment_size_before,noindex"`
	SegmentSizeAfter       int64            `gae:"segment_size_after,noindex"`
	MedianBeforeAnomaly    float64          `gae:"median_before_anomaly,noindex"`
	MedianAfterAnomaly     float64          `gae:"median_after_anomaly,noindex"`
	StdDevBeforeAnomaly    float64          `gae:"std_dev_before_anomaly,noindex"`
	WindowEndRevision      int64            `gae:"window_end_revision,noindex"`
	TStatistic             float64          `gae:"t_statistic,noindex"`
	DegreesOfFreedom       float64          `gae:"degrees_of_freedom,noindex"`
	PValue                 float64          `gae:"p_value,noindex"`
	IsImprovement          bool             `gae:"is_improvement"`
	Recovered              bool             `gae:"recovered"`
	RefTest                *datastore.Key   `gae:"ref_test,noindex"`
	Units                  string           `gae:"units,noindex"`
	RecipeBisects          []*datastore.Key `gae:"recipe_bisects,noindex"`
	PinpointBisects        []string         `gae:"pinpoint_bisects,noindex"`
	EarliestInputTimestamp time.Time        `gae:"earliest_input_timestamp"`
	LatestInputTimestamp   time.Time        `gae:"latest_input_timestamp"`
}
