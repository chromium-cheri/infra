// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package datastore

import (
	"context"
	"reflect"
	"testing"

	"cloud.google.com/go/firestore"
)

type FakeClient struct {
	T            *testing.T
	ExpectedSets map[string]map[string]interface{}
	EmptyGets    bool
	Gets         map[string]map[string]interface{}
}

func (f *FakeClient) Close() {}

func (f *FakeClient) Set(_ context.Context, _, key string, value interface{}, _ ...firestore.SetOption) error {
	expected, ok := f.ExpectedSets[key]
	if !ok {
		f.T.Fatalf("unexpected set for key %s", key)
	} else if !reflect.DeepEqual(expected, value) {
		f.T.Fatalf("mismatch on set for key %s: expected %#v, got %#v", key, expected, value)
	}

	return nil
}

func (f *FakeClient) SetNested(_ context.Context, _, key1, key2 string, value interface{}, _ ...firestore.SetOption) error {
	if data, ok1 := f.ExpectedSets[key1]; !ok1 {
		f.T.Fatalf("unexpected set for key %s/%s", key1, key2)
	} else if expected, ok2 := data[key2]; !ok2 {
		f.T.Fatalf("unexpected set for key %s/%s", key1, key2)
	} else if !reflect.DeepEqual(expected, value) {
		key := key1 + "/" + key2
		f.T.Fatalf("mismatch on set for key %s: expected %#v, got %#v", key, expected, value)
	}

	return nil
}

func (f *FakeClient) Get(_ context.Context, _, key string) (map[string]interface{}, error) {
	if f.EmptyGets {
		return make(map[string]interface{}), nil
	}
	data, ok := f.Gets[key]
	if !ok {
		f.T.Fatalf("unexpected get for key %s", key)
	}
	return data, nil
}
