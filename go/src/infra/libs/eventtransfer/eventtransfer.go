// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package eventtransfer

import (
	"fmt"
	"reflect"
	"time"

	"cloud.google.com/go/bigquery"
	"golang.org/x/net/context"
)

// EventTransfer contains the necessary data for streaming data to BigQuery.
type EventTransfer struct {
	datasetID string
	tableID   string
	u         *bigquery.Uploader
	s         bigquery.Schema
}

// NewEventTransfer constructs a new EventTransfer struct.
func NewEventTransfer(ctx context.Context, datasetID, tableID string, skipInvalid, ignoreUnknown bool) (*EventTransfer, error) {
	c, err := bigquery.NewClient(ctx, "chrome-infra-events")
	if err != nil {
		return nil, err
	}
	t := c.Dataset(datasetID).Table(tableID)
	md, err := t.Metadata(ctx)
	if err != nil {
		return nil, err
	}
	u := t.Uploader()
	u.SkipInvalidRows = skipInvalid
	u.IgnoreUnknownValues = ignoreUnknown
	return &EventTransfer{
		datasetID,
		tableID,
		u,
		md.Schema,
	}, nil
}

// Put uploads one or more rows to the BigQuery service. src is expected to
// be a struct matching the schema in EventTransfer, or a slice containing
// such structs. Put takes care of adding InsertIDs, used by BigQuery to
// deduplicate rows.
//
// Put returns a PutMultiError if one or more rows failed to be uploaded.
// The PutMultiError contains a RowInsertionError for each failed row.
//
// Put will retry on temporary errors. If the error persists, the call will
// run indefinitely. Because of this, Put adds a timeout to the Context.
//
// See bigquery documentation and source code for detailed information on how
// struct values are mapped to rows.
func (et EventTransfer) Put(ctx context.Context, src interface{}) error {
	ctx, cancel := context.WithTimeout(ctx, 1000*time.Millisecond)
	defer cancel()
	if err := et.u.Put(ctx, prepareSrc(et.s, src)); err != nil {
		return err
	}
	return nil
}

func prepareSrc(s bigquery.Schema, src interface{}) []*bigquery.StructSaver {
	prepared := []*bigquery.StructSaver{}

	switch reflect.ValueOf(src).Kind() {
	case reflect.Slice:
		v := reflect.ValueOf(src)
		for i := 0; i < v.Len(); i++ {
			ss := &bigquery.StructSaver{
				Schema:   s,
				InsertID: generateInsertID(),
				Struct:   v.Index(i),
			}
			prepared = append(prepared, ss)
		}
	case reflect.Struct:
		ss := &bigquery.StructSaver{
			Schema:   s,
			InsertID: generateInsertID(),
			Struct:   src,
		}
		prepared = append(prepared, ss)
	}
	return prepared
}

func generateInsertID() string {
	return fmt.Sprintf("cit_event_%d", time.Now().UnixNano())
}
