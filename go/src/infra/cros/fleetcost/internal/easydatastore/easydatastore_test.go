// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package easydatastore

import (
	"context"
	"testing"

	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/gae/service/datastore"
)

func TestPutOneGetOne(t *testing.T) {
	t.Parallel()

	ctx := memory.Use(context.Background())
	datastore.GetTestable(ctx).Consistent(true)

	key := datastore.NewKey(ctx, "fake-kind", "", 1, nil)
	propertyMap := datastore.PropertyMap{
		"a": datastore.MkProperty(7),
	}

	if err := PutOneByKey(ctx, "fake-kind", key, propertyMap); err != nil {
		t.Errorf("inserting value: %s", err)
	}

	readValue, err := GetOneByKey(ctx, key)
	if err != nil {
		t.Errorf("retrieving value: %s", err)
	}

	if readValue == nil {
		t.Error("readValue is unexpectedly nil")
	} else {
		var property datastore.Property = readValue["a"].(datastore.Property)
		if property.Value().(int64) != 7 {
			t.Errorf("property a should have been 7 but wasn't")
		}
	}
}
