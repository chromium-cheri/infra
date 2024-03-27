// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package easydatastore

import (
	"context"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

func PutOneByKey(ctx context.Context, kind string, key *datastore.Key, propertyMap datastore.PropertyMap) error {
	propertyMap["$kind"] = datastore.MkProperty(kind)
	propertyMap["__key__"] = datastore.MkProperty(key)
	return datastore.Put(ctx, propertyMap)
}

func GetOneByKey(ctx context.Context, key *datastore.Key) (datastore.PropertyMap, error) {
	ok := false
	merr := errors.NewMultiError()
	multiMetaGetter := datastore.NewMultiMetaGetter([]datastore.PropertyMap{nil})
	datastore.Raw(ctx).GetMulti([]*datastore.Key{key}, multiMetaGetter, func(idx int, propertyMap datastore.PropertyMap, err error) {
		if idx == 0 {
			multiMetaGetter[0] = propertyMap
			merr = append(merr, err)
			ok = true
		}
	})
	propertyMap := multiMetaGetter[0].(datastore.PropertyMap)
	if ok {
		return propertyMap, nil
	}
	return nil, merr
}
