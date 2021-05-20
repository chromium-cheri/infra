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

type RevisionRange struct {
	Repository string `datastore:"repository"`
	Start      int64  `datastore:"start"`
	End        int64  `datastore:"end"`
}

type BugInfo struct {
	Project string `datastore:"project"`
	BugId   int64  `datastore:"bug_id"`
}

// Definition of an AlertGroup model.
// This is a golang copy of a corresponding type from python codebase:
// https://source.chromium.org/chromium/chromium/src/+/master:third_party/catapult/dashboard/dashboard/models/alert_group.py
type AlertGroup struct {
	Id *datastore.Key `datastore:"-"`

	Name             string           `datastore:"name"`
	Domain           string           `datastore:"domain"`
	SubscriptionName string           `datastore:"subscription_name"`
	Created          time.Time        `datastore:"created,noindex"`
	Updated          time.Time        `datastore:"updated,noindex"`
	Status           int64            `datastore:"status,noindex"`
	GroupType        int64            `datastore:"group_type,noindex"`
	Active           bool             `datastore:"active"`
	Revision         *RevisionRange   `datastore:"revision"`
	Bug              *BugInfo         `datastore:"bug"`
	ProjectId        string           `datastore:"project_id"`
	BisectionIds     []string         `datastore:"bisection_ids,noindex"`
	Anomalies        []*datastore.Key `datastore:"anomalies,noindex"`
}
