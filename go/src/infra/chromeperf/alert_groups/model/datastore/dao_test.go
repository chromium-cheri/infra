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
	"context"
	"testing"
	"time"

	"infra/chromeperf/alert_groups/model"

	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/gae/service/datastore"

	. "github.com/smartystreets/goconvey/convey"
)

func TestAlertGroupModel(t *testing.T) {
	t.Parallel()
	ctx := memory.Use(context.Background())

	Convey("With DAO objects created", t, func() {
		alertGroupDao := AlertGroupDAO{ctx}
		anomalyDao := AnomalyDAO{ctx}

		Convey("With AlertGroup and Anomaly structs stored", func() {
			now := time.Now()

			sourceAnomalies := []Anomaly{
				{
					InternalOnly: false,
					Timestamp:    now,
					State:        "test state",
				},
				{
					InternalOnly: true,
					Timestamp:    now,
					State:        "test state",
				},
			}

			for i := range sourceAnomalies {
				err := datastore.Put(ctx, &sourceAnomalies[i])
				So(err, ShouldBeNil)
			}

			sourceGroup := AlertGroup{
				ID:      datastore.NewKey(ctx, "AlertGroup", "uuid", 0, nil),
				Name:    "test group",
				Created: now,
				Updated: now,
				Anomalies: []*datastore.Key{
					datastore.KeyForObj(ctx, &sourceAnomalies[0]),
					datastore.KeyForObj(ctx, &sourceAnomalies[1]),
				},
			}

			err := datastore.Put(ctx, &sourceGroup)
			So(err, ShouldBeNil)

			Convey("We can retreive them by key with DAO", func() {
				storedGroup, err := alertGroupDao.Get(model.Key(DatastoreKey{sourceGroup.ID}))
				So(err, ShouldBeNil)
				So(storedGroup, ShouldResemble, datastoreAlertGroupToModel(&sourceGroup))

				for i, key := range storedGroup.Anomalies {
					storedAnomaly, err := anomalyDao.Get(key)
					So(err, ShouldBeNil)
					So(storedAnomaly, ShouldResemble, datastoreAnomalyToModel(&sourceAnomalies[i]))
				}
			})
		})
	})
}
