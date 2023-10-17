// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package mocks

import (
	"context"
	"infra/appengine/chrome-test-health/datastorage"
	"reflect"

	"cloud.google.com/go/datastore"
)

type MockDataStoreClient struct {
	MockData []struct {
		EntityName string
		Data       interface{}
	}
	Error error
}

func (c MockDataStoreClient) makeKey(
	entity string,
	key interface{},
	parent interface{},
	parentKey interface{},
) *datastore.Key {
	var pKey *datastore.Key
	if parent != nil {
		switch k := parentKey.(type) {
		case int64:
			pKey = datastore.IDKey(parent.(string), k, nil)
		case string:
			pKey = datastore.NameKey(parent.(string), k, nil)
		}
	}

	var eKey *datastore.Key
	switch k := key.(type) {
	case int64:
		eKey = datastore.IDKey(entity, k, pKey)
	case string:
		eKey = datastore.NameKey(entity, k, pKey)
	}

	return eKey
}

func (c MockDataStoreClient) Get(
	ctx context.Context,
	result interface{},
	entityName string,
	key interface{},
	options ...interface{},
) error {
	if c.Error != nil {
		return c.Error
	}
	for _, ob := range c.MockData {
		if ob.EntityName != entityName {
			continue
		}

		obKey := reflect.ValueOf(ob.Data).Elem().FieldByName("Key").Interface().(*datastore.Key)

		var resKey *datastore.Key
		if len(options) == 2 {
			resKey = c.makeKey(entityName, key, options[0], options[1])
		} else {
			resKey = c.makeKey(entityName, key, nil, nil)
		}

		if obKey.Equal(resKey) {
			res := reflect.ValueOf(result).Elem()
			res.Set(reflect.ValueOf(ob.Data).Elem())
			return nil
		}
	}
	return nil
}

func (c MockDataStoreClient) Query(
	ctx context.Context,
	result interface{},
	entityName string,
	filters []datastorage.QueryFilter,
	order interface{},
	limit int,
	options ...interface{}) error {
	if c.Error != nil {
		return c.Error
	}
	for _, ob := range c.MockData {
		if ob.EntityName != entityName {
			continue
		}

		res := reflect.ValueOf(result).Elem()
		res.Set(reflect.Append(res, reflect.ValueOf(ob.Data).Elem()))
	}
	return nil
}
