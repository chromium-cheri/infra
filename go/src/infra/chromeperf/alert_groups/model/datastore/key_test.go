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

	"infra/chromeperf/alert_groups/model"

	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/gae/service/datastore"

	. "github.com/smartystreets/goconvey/convey"
)

type UnknownKey int

func (self UnknownKey) Type() model.KeyType {
	return model.KeyType(42)
}

func TestKeyConversions(t *testing.T) {
	t.Parallel()
	ctx := memory.Use(context.Background())

	Convey("A model Key represented by string can be converted to datastore Key", t, func() {
		modelKey := model.Key(model.StringID("test id"))
		datastoreKey, err := modelKeyToDatastoreKey(ctx, "TestEntity", modelKey)
		So(err, ShouldBeNil)
		So(datastoreKey, ShouldResemble, datastore.MakeKey(ctx, "TestEntity", "test id"))
	})

	Convey("A model Key represented by int can be converted to datastore Key", t, func() {
		modelKey := model.Key(model.IntID(42))
		datastoreKey, err := modelKeyToDatastoreKey(ctx, "TestEntity", modelKey)
		So(err, ShouldBeNil)
		So(datastoreKey, ShouldResemble, datastore.MakeKey(ctx, "TestEntity", 42))
	})

	Convey("A model Key represented by datastore Key can be converted back", t, func() {
		datastoreKey := datastore.MakeKey(ctx, "TestEntity", 42)
		modelKey := model.Key(DatastoreKey{datastoreKey})
		convertedDatastoreKey, err := modelKeyToDatastoreKey(ctx, "TestEntity", modelKey)
		So(err, ShouldBeNil)
		So(convertedDatastoreKey, ShouldEqual, datastoreKey)
	})

	Convey("A model Key represented by unknown type can NOT be converted to datastore Key", t, func() {
		modelKey := model.Key(UnknownKey(42))
		datastoreKey, err := modelKeyToDatastoreKey(ctx, "TestEntity", modelKey)
		So(err, ShouldNotBeNil)
		So(datastoreKey, ShouldBeNil)
	})

	Convey("Given a list of valid model Keys", t, func() {
		originalDatastoreKey := datastore.MakeKey(ctx, "TestEntity", 42)
		modelKeys := []model.Key{
			model.Key(model.IntID(42)),
			model.Key(DatastoreKey{originalDatastoreKey}),
			model.Key(model.StringID("test id")),
		}

		Convey("It can be converted to list of datastore Keys", func() {
			datastoreKeys, err := listToDatastoreKeys(ctx, "TestEntity", modelKeys)
			So(err, ShouldBeNil)
			So(datastoreKeys, ShouldResemble, []*datastore.Key{
				datastore.MakeKey(ctx, "TestEntity", 42),
				originalDatastoreKey,
				datastore.MakeKey(ctx, "TestEntity", "test id"),
			})
		})

		Convey("If an invalid key is added, the whole conversion should fail", func() {
			modelKeys = append(modelKeys, model.Key(UnknownKey(42)))
			datastoreKeys, err := listToDatastoreKeys(ctx, "TestEntity", modelKeys)
			So(err, ShouldNotBeNil)
			So(datastoreKeys, ShouldBeNil)
		})
	})

	Convey("Given a list datastore Keys can be converted to model Keys and back", t, func() {
		datastoreKeys := []*datastore.Key{
			datastore.MakeKey(ctx, "TestEntity", 42),
			datastore.MakeKey(ctx, "TestEntity", "test id"),
		}
		modelKeys := listToModelKeys(datastoreKeys)
		convertedDatastoreKeys, err := listToDatastoreKeys(ctx, "TestEntity", modelKeys)
		So(err, ShouldBeNil)
		So(datastoreKeys, ShouldResemble, convertedDatastoreKeys)
	})
}
