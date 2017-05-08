// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"reflect"
	"testing"

	"cloud.google.com/go/bigquery"
	"golang.org/x/net/context"
)

func testField(n, d, t string) Field {
	return Field{
		Name:        n,
		Description: d,
		Type:        t,
	}
}

func testFieldSchema(n, d, t string) *bigquery.FieldSchema {
	return &bigquery.FieldSchema{
		Name:        n,
		Description: d,
		Type:        bigquery.FieldType(t),
	}
}

func testSchema(datasetID, tableID string, fields []Field) Schema {
	return Schema{datasetID, tableID, fields}
}

func testDef(datasetID, tableID string, fs []*bigquery.FieldSchema) tableDef {
	toUpdate := bigquery.TableMetadataToUpdate{Schema: bigquery.Schema(fs)}
	return tableDef{datasetID, tableID, toUpdate}
}

func TestTableDefs(t *testing.T) {
	f := []Field{testField("test_field", "test description", "STRING")}
	got := tableDefs([]Schema{testSchema("test_dataset", "test_table", f)})
	fs := []*bigquery.FieldSchema{
		testFieldSchema("test_field", "test description", "STRING"),
	}
	want := []tableDef{testDef("test_dataset", "test_table", fs)}
	if !(reflect.DeepEqual(got, want)) {
		t.Errorf("got: %v; want: %v", got, want)
	}
}

func TestBQSchema(t *testing.T) {
	f := []Field{testField("test_field", "test description", "STRING")}
	got := bqSchema(f)
	fs := testFieldSchema("test_field", "test description", "STRING")
	want := bigquery.Schema([]*bigquery.FieldSchema{fs})
	if !(reflect.DeepEqual(got, want)) {
		t.Errorf("got: %v; want: %v", got, want)
	}
}

func TestBQField(t *testing.T) {
	f := testField("test_field", "test description", "STRING")
	want := testFieldSchema("test_field", "test description", "STRING")
	got := bqField(f)
	if !(reflect.DeepEqual(got, want)) {
		t.Errorf("got: %v; want: %v", got, want)
	}
}

func TestSchemasFromFile(t *testing.T) {
	got := schemasFromFile("test.json")
	fs := []Field{
		testField("field1", "test field", "STRING"),
		testField("field2", "test field 2", "INTEGER"),
	}
	want := []Schema{testSchema("test_dataset", "test_table", fs)}
	if !(reflect.DeepEqual(got, want)) {
		t.Errorf("got: %v; want: %v", got, want)
	}
}

func TestUpdateFromTableDef(t *testing.T) {
	ctx := context.Background()
	ts := localTableStore{}
	datasetID := "test_dataset"
	tableID := "test_table"

	field := testFieldSchema("test_field", "test description", "STRING")
	anotherField := testFieldSchema("field_2", "another field", "STRING")
	tcs := [][]*bigquery.FieldSchema{
		{field},
		{field, anotherField},
	}
	for _, tc := range tcs {
		td := testDef(datasetID, tableID, tc)
		err := updateFromTableDef(ctx, ts, td)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ts.getTableMetadata(ctx, datasetID, tableID)
		if err != nil {
			t.Fatal(err)
		}
		want := &bigquery.TableMetadata{Schema: bigquery.Schema(tc)}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got: %v; want: %v", got, want)
		}
	}
}
