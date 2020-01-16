// Copyright 2019 The LUCI Authors.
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

package dronecfg

import (
	"context"
	"reflect"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/gae/impl/memory"
	"go.chromium.org/gae/service/datastore"
)

const droneName = "belfast-drone.example.com"

func TestDroneConfig(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ctx = memory.Use(ctx)
	uuid := "5208f074-8632-4665-ab9e-324579917f36"
	e := Entity{
		Hostname: droneName,
		DUTs: []DUT{
			{ID: uuid, Hostname: "dut1.example.com"},
		},
	}
	entities := []Entity{e}
	Convey("Test Update and Get", t, func() {
		if err := Update(ctx, entities); err != nil {
			t.Fatalf("Update returned error: %s", err)
		}
		// Force update since the fake datastore simulates update latency.
		datastore.Raw(ctx).GetTestable().CatchupIndexes()
		got, err := Get(ctx, "belfast-drone.example.com")
		if err != nil {
			t.Fatalf("Get returned error: %s", err)
		}
		// Hide the ConfigSet parent key because it gets set automatically.
		got.ConfigSet = nil
		if !reflect.DeepEqual(got, e) {
			t.Errorf("Get() = %#v; want %#v", got, e)
		}

		Convey("Test merging to an existing drone", func() {
			uuid2 := "00000000-0000-0000-0000-000000000000"
			e2 := Entity{
				Hostname: droneName,
				DUTs: []DUT{
					{ID: uuid2, Hostname: "dut2.example.com"},
				},
			}
			if err := MergeDUTs(ctx, []Entity{e2}, nil); err != nil {
				t.Fatalf("MergeDUTs returned error: %s", err)
			}
			got, err := Get(ctx, droneName)
			if err != nil {
				t.Fatalf("Get returned error: %s", err)
			}
			// Hide the ConfigSet parent key because it gets set automatically.
			So(got.DUTs, ShouldHaveLength, 2)
			// DUTs are sorted by the order of ID.
			So(got.DUTs[0].Hostname, ShouldEqual, "dut2.example.com")
			So(got.DUTs[0].ID, ShouldEqual, uuid2)
			So(got.DUTs[1].Hostname, ShouldEqual, "dut1.example.com")
			So(got.DUTs[1].ID, ShouldEqual, uuid)

			if err := MergeDUTs(ctx, nil, []Entity{e}); err != nil {
				t.Fatalf("Update returned error: %s", err)
			}
			got, err = Get(ctx, droneName)
			if err != nil {
				t.Fatalf("Get returned error: %s", err)
			}
			// Hide the ConfigSet parent key because it gets set automatically.
			So(got.DUTs, ShouldHaveLength, 1)
			// DUTs are sorted by the order of ID.
			So(got.DUTs[0].Hostname, ShouldEqual, "dut2.example.com")
		})

		Convey("Test merging with same id", func() {
			e2 := Entity{
				Hostname: droneName,
				DUTs: []DUT{
					{ID: uuid, Hostname: "new.hostname"},
				},
			}
			if err := MergeDUTs(ctx, []Entity{e2}, nil); err != nil {
				t.Fatalf("MergeDUTs returned error: %s", err)
			}
			got, err := Get(ctx, droneName)
			if err != nil {
				t.Fatalf("Get returned error: %s", err)
			}
			// Hide the ConfigSet parent key because it gets set automatically.
			So(got.DUTs, ShouldHaveLength, 1)
			So(got.DUTs[0].Hostname, ShouldEqual, "new.hostname")
			So(got.DUTs[0].ID, ShouldEqual, uuid)
		})

	})
	Convey("Test merging to a new drone", t, func() {
		newDroneName := "new.drone.name"
		e := Entity{
			Hostname: newDroneName,
			DUTs: []DUT{
				{ID: uuid, Hostname: "new.dut.hostname"},
			},
		}
		if err := MergeDUTs(ctx, []Entity{e}, nil); err != nil {
			t.Fatalf("MergeDUTs returned error: %s", err)
		}
		// Force update since the fake datastore simulates update latency.
		datastore.Raw(ctx).GetTestable().CatchupIndexes()
		got, err := Get(ctx, newDroneName)
		if err != nil {
			t.Fatalf("Get returned error: %s", err)
		}
		So(got, ShouldNotBeNil)
		So(got.Hostname, ShouldEqual, newDroneName)
		So(got.DUTs, ShouldHaveLength, 1)
		So(got.DUTs[0].Hostname, ShouldEqual, "new.dut.hostname")
		So(got.DUTs[0].ID, ShouldEqual, uuid)
	})
}
