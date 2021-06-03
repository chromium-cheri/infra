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

type RevisionRange struct {
	Repository string `gae:"repository"`
	Start      int64  `gae:"start"`
	End        int64  `gae:"end"`
}

type BugInfo struct {
	Project string `gae:"project"`
	BugId   int64  `gae:"bug_id"`
}

// Definition of an AlertGroup model.
// This is a golang copy of a corresponding type from python codebase:
// https://source.chromium.org/chromium/chromium/src/+/master:third_party/catapult/dashboard/dashboard/models/alert_group.py
type AlertGroup struct {
	ID *datastore.Key `gae:"$key"`

	// Properties that are in the original schema, but not added to this one.
	// Will be carried around without changes. If you need to use one of these
	// fields - add it to the schema.
	Expando datastore.PropertyMap `gae:",extra"`

	Name             string           `gae:"name"`
	Domain           string           `gae:"domain"`
	SubscriptionName string           `gae:"subscription_name"`
	Created          time.Time        `gae:"created,noindex"`
	Updated          time.Time        `gae:"updated,noindex"`
	Status           int64            `gae:"status,noindex"`
	GroupType        int64            `gae:"group_type,noindex"`
	Active           bool             `gae:"active"`
	Revision         RevisionRange    `gae:"revision"`
	Bug              BugInfo          `gae:"bug"`
	ProjectId        string           `gae:"project_id"`
	BisectionIds     []string         `gae:"bisection_ids,noindex"`
	Anomalies        []*datastore.Key `gae:"anomalies,noindex"`
}
