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

func TestTableDefs(t *testing.T) {
	s := []JSONSchema{
		{
			DatasetID: "test_dataset",
			TableID:   "test_table",
			Fields: []JSONField{
				{
					Name:        "test_field",
					Description: "test description",
					Type:        "STRING",
				},
			},
		},
	}
	got := tableDefs(s)
	want := []tableDef{
		{
			datasetID: "test_dataset",
			tableID:   "test_table",
			toUpdate: bigquery.TableMetadataToUpdate{
				Schema: bigquery.Schema{
					&bigquery.FieldSchema{
						Name:        "test_field",
						Description: "test description",
						Type:        bigquery.StringFieldType,
					},
				},
			},
		},
	}
	if !(reflect.DeepEqual(got, want)) {
		t.Errorf("got: %v; want: %v", got, want)
	}
}

func TestBQSchema(t *testing.T) {
	f := []JSONField{
		{
			Name:        "test_field",
			Description: "test description",
			Type:        "STRING",
		},
	}
	got := bqSchema(f)
	want := bigquery.Schema{
		&bigquery.FieldSchema{
			Name:        "test_field",
			Description: "test description",
			Type:        bigquery.StringFieldType,
		},
	}
	if !(reflect.DeepEqual(got, want)) {
		t.Errorf("got: %v; want: %v", got, want)
	}
}

func TestBQField(t *testing.T) {
	f := JSONField{
		Name:        "test_field",
		Description: "test description",
		Type:        "STRING",
	}
	got := bqField(f)
	want := &bigquery.FieldSchema{
		Name:        "test_field",
		Description: "test description",
		Type:        bigquery.StringFieldType,
	}
	if !(reflect.DeepEqual(got, want)) {
		t.Errorf("got: %v; want: %v", got, want)
	}
}

func TestSchemasFromFile(t *testing.T) {
	got := schemasFromFile("test.json")
	want := []JSONSchema{
		{
			DatasetID: "test_dataset",
			TableID:   "test_table",
			Fields: []JSONField{
				{
					Name:        "field1",
					Description: "test field",
					Type:        "STRING",
				},
				{
					Name:        "field2",
					Description: "test field 2",
					Type:        "INTEGER",
				},
			},
		},
	}
	if !(reflect.DeepEqual(got, want)) {
		t.Errorf("got: %v; want: %v", got, want)
	}
}

func TestUpdateFromTableDef(t *testing.T) {
	ctx := context.Background()
	ts := localTableStore{}
	datasetID := "test_dataset"
	tableID := "test_table"

	field := &bigquery.FieldSchema{
		Name:        "test_field",
		Description: "test description",
		Type:        bigquery.StringFieldType,
	}
	anotherField := &bigquery.FieldSchema{
		Name:        "field_2",
		Description: "another field",
		Type:        bigquery.StringFieldType,
	}
	tcs := [][]*bigquery.FieldSchema{
		{field},
		{field, anotherField},
	}
	for _, tc := range tcs {
		td := tableDef{
			datasetID: datasetID,
			tableID:   tableID,
			toUpdate: bigquery.TableMetadataToUpdate{
				Schema: bigquery.Schema(tc),
			},
		}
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
