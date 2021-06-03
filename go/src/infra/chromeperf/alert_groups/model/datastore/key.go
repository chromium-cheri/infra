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
	"fmt"

	"infra/chromeperf/alert_groups/model"

	"github.com/pkg/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

type DatastoreKey struct {
	Key *datastore.Key
}

func (self DatastoreKey) Type() model.KeyType {
	return model.KeyTypeDatastore
}

func modelKeyToDatastoreKey(ctx context.Context, kind string, key model.Key) (*datastore.Key, error) {
	switch keyType := key.Type(); keyType {
	case model.KeyTypeString:
		return datastore.NewKey(ctx, kind, string(key.(model.StringID)), 0, nil), nil
	case model.KeyTypeInt:
		return datastore.NewKey(ctx, kind, "", int64(key.(model.IntID)), nil), nil
	case model.KeyTypeDatastore:
		return key.(DatastoreKey).Key, nil
	default:
		return nil, errors.New(fmt.Sprint("Key type \"", keyType, "\" is unsupported by the Datastore DAO."))
	}
}

func listToModelKeys(list []*datastore.Key) []model.Key {
	modelList := make([]model.Key, len(list))
	for i := range list {
		modelList[i] = model.Key(DatastoreKey{list[i]})
	}
	return modelList
}

func listToDatastoreKeys(ctx context.Context, entityKind string, list []model.Key) (_ []*datastore.Key, err error) {
	datastoreList := make([]*datastore.Key, len(list))
	for i := range list {
		datastoreList[i], err = modelKeyToDatastoreKey(ctx, entityKind, list[i])
		if err != nil {
			return nil, errors.Wrap(err, "One of the keys couldn't be converted.")
		}
	}
	return datastoreList, nil
}
