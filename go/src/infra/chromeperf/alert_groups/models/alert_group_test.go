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

package models

import (
	"context"
	"testing"
	"time"
	"os/exec"
	"os"
	"fmt"
	"strings"

	"cloud.google.com/go/datastore"

	. "github.com/smartystreets/goconvey/convey"
)

func TestAlertGroupModel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	err := exec.CommandContext(ctx, "gcloud", "beta", "emulators", "datastore", "start").Start()
	if err != nil {
		fmt.Println("*****")
		fmt.Println(err)
	}
	output, _ := exec.CommandContext(ctx, "gcloud", "beta", "emulators", "datastore", "env-init").Output()
	cmd_lines := strings.FieldsFunc(string(output), func(r rune) bool { return r == '\n' })
	for _, line := range cmd_lines {
		fmt.Println(line)
		args := strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '=' })
		fmt.Println(args)
		err := os.Setenv(args[1], args[2])
		if err != nil {
			fmt.Println("*****")
			fmt.Println(err)
		}
	}
	fmt.Println()
	fmt.Println("----")

	// Only pass t into top-level Convey calls
	Convey("Given an initialized AlertGroup struct", t, func() {
		now := time.Now()
		group_entity := AlertGroup{
			Name:             "test group",
			Domain:           "main",
			SubscriptionName: "test subscription",
			Created:          now,
			Updated:          now,
			Status:           1, // untriaged
			GroupType:        0, // test suite
			Active:           true,
			Revision: &RevisionRange{
				Repository: "test repository",
				Start:      1,
				End:        5,
			},
			Bug: &BugInfo{
				Project: "chromium",
				BugId:   42,
			},
			ProjectId: "chromium",
			// BisectionIds: []string
			Anomalies: []*datastore.Key{
				datastore.NameKey("Anomaly", "fake_key_1", nil),
				datastore.NameKey("Anomaly", "fake_key_2", nil),
				datastore.NameKey("Anomaly", "fake_key_3", nil),
			},
		}

		Convey("After we save it to Datastore", func() {
			client, create_ds_client_err := datastore.NewClient(ctx, "chromeperf")
			So(create_ds_client_err, ShouldEqual, nil)
			defer client.Close()

			incomplete_key := datastore.IncompleteKey("AlertGroup", nil)
			_, put_entity_err := client.Put(ctx, incomplete_key, &group_entity)
			So(put_entity_err, ShouldEqual, nil)
			// So(1, ShouldEqual, 2)
		})
	})
}
