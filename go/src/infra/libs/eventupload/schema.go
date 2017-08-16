// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventupload

import (
	"reflect"
	"sync"

	"cloud.google.com/go/bigquery"
)

// globalSchemaRegistry is a global SchemaRegistry instance.
var globalSchemaRegistry SchemaRegistry

// SchemaRegistry is a registry of constructed schemas. It is used to prevent
// multiple uploads of the same struct type from requiring a full schema
// regeneration.
//
// A zero-value schema registry is valid. SchemaRegistry is safe for concurrent
// use.
type SchemaRegistry struct {
	schemas map[reflect.Type]bigquery.Schema
	lock    sync.RWMutex
}

// SchemaFor returns the BigQuery schema for the sepcified struct's type. If
// no schema is registered, one will be created.
func (reg *SchemaRegistry) SchemaFor(v interface{}) (bigquery.Schema, error) {
	typ := reflect.TypeOf(v)

	// Fast path: have we already generated this schema?
	reg.lock.RLock()
	schema := reg.schemas[typ]
	reg.lock.RUnlock()

	if schema != nil {
		return schema, nil
	}

	// Slow path: generate a schema for this struct, while holding the write lock.
	reg.lock.Lock()
	defer reg.lock.Unlock()

	if schema = reg.schemas[typ]; schema != nil {
		return schema, nil
	}

	var err error
	if schema, err = bigquery.InferSchema(v); err != nil {
		return nil, err
	}

	if reg.schemas == nil {
		reg.schemas = make(map[reflect.Type]bigquery.Schema)
	}
	reg.schemas[typ] = schema
	return schema, nil
}
