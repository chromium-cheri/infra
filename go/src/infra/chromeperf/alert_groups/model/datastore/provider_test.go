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

package datastore

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"testing"
	"time"

	"infra/chromeperf/alert_groups/model"

	"cloud.google.com/go/datastore"

	. "github.com/smartystreets/goconvey/convey"
)

func startDatastoreEmulator() error {
	if err := exec.Command("gcloud", "beta", "emulators", "datastore", "start", "--no-store-on-disk", "--host-port=127.0.0.1:1234").Start(); err != nil {
		return err
	}

	// Wait for datastore emulator to startup.
	time.Sleep(5 * time.Second)

	output, err := exec.Command("gcloud", "beta", "emulators", "datastore", "env-init").Output()
	if err != nil {
		return err
	}
	// output is a set of lines of format "export <NAME>=<value>"
	re := regexp.MustCompile("export\\ (.+?)=(.+?)\n")
	matches := re.FindAllStringSubmatch(string(output), -1)
	for _, match := range matches {
		err := os.Setenv(match[1], match[2])
		if err != nil {
			return err
		}
	}

	return nil
}

func TestAlertGroupModel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	Convey("Given Datastore service", t, func() {
		err := startDatastoreEmulator()
		So(err, ShouldBeNil)

		client, err := datastore.NewClient(ctx, datastore.DetectProjectID)
		So(err, ShouldBeNil)
		defer client.Close()

		// Only pass t into top-level Convey calls
		Convey("With AlertGroup and Anomaly structs stored", func() {
			now := time.Now()

			anomaly_1 := model.Anomaly{
				InternalOnly: false,
			}
			anomaly_key := datastore.IncompleteKey("Anomaly", nil)
			anomaly_key, err = client.Put(ctx, anomaly_key, &anomaly_1)
			So(err, ShouldBeNil)

			anomaly_2 := model.Anomaly{
				InternalOnly: false,
			}
			anomaly_key_2 := datastore.IncompleteKey("Anomaly", nil)
			anomaly_key_2, err = client.Put(ctx, anomaly_key, &anomaly_2)
			So(err, ShouldBeNil)

			group_entity := model.AlertGroup{
				Name:             "test group",
				Domain:           "main",
				SubscriptionName: "test subscription",
				Created:          now,
				Updated:          now,
				Status:           1, // untriaged
				GroupType:        0, // test suite
				Active:           true,
				Revision: &model.RevisionRange{
					Repository: "test repository",
					Start:      1,
					End:        5,
				},
				Bug: &model.BugInfo{
					Project: "chromium",
					BugId:   42,
				},
				ProjectId: "chromium",
				// BisectionIds: []string
				Anomalies: []*datastore.Key{
					datastore.NameKey("Anomaly", "anomaly_key_1", anomaly_key),
					datastore.NameKey("Anomaly", "anomaly_key_2", anomaly_key_2),
				},
			}

			key := datastore.NameKey("AlertGroup", "alert_group_test_key", nil)
			_, err = client.Put(ctx, key, &group_entity)
			So(err, ShouldBeNil)

			Convey("We can retreive it by key with DAO", func() {
				dao := &AlertGroupDAO{Client: client, Ctx: &ctx}
				copy_group_entity, err := dao.Get(key.Name)

				So(err, ShouldBeNil)
				So(copy_group_entity.Name, ShouldEqual, group_entity.Name)
				So(copy_group_entity.Anomalies, ShouldResemble, group_entity.Anomalies)
			})
		})
	})
}
