package main

import (
	"net/http"
	"reflect"
	"testing"

	"cloud.google.com/go/bigquery"
	"golang.org/x/net/context"
	"google.golang.org/api/googleapi"
)

type testSchema struct {
	testField string
}

type otherTestSchema struct {
	testField int
}

func newTestSchema(t *testing.T) bigquery.Schema {
	s, err := bigquery.InferSchema(testSchema{})
	if err != nil {
		t.Log(err.Error())
		t.Fail()
	}
	return s
}

func TestCreateTable(t *testing.T) {
	ctx := context.Background()
	datasetID := "test_dataset"
	tableID := "test_table"
	s := newTestSchema(t)
	t.Run("SimpleCreate", func(t *testing.T) {
		ts := localTableStore{}
		err := ts.createTable(ctx, datasetID, tableID, s)
		if err != nil {
			t.Logf(err.Error())
			t.Fail()
		}
		want := &bigquery.TableMetadata{Schema: s}
		md, err := ts.getTableMetadata(ctx, datasetID, tableID)
		if err != nil {
			t.Logf(err.Error())
			t.Fail()
		}
		if !reflect.DeepEqual(md, want) {
			t.Logf("Have %v Want %v", md, want)
			t.Fail()
		}
	})
	t.Run("AlreadyCreated", func(t *testing.T) {
		ts := localTableStore{}
		err := ts.createTable(ctx, datasetID, tableID, s)
		if err != nil {
			t.Logf(err.Error())
			t.Fail()
		}
		want := &googleapi.Error{Code: http.StatusConflict}
		err = ts.createTable(ctx, datasetID, tableID, s)
		e, ok := err.(*googleapi.Error)
		if !(ok && e.Code == http.StatusConflict) {
			t.Logf("Have %v Want %v", e, want)
			t.Fail()
		}
	})
}

func TestGetTableMetadata(t *testing.T) {
	ctx := context.Background()
	datasetID := "test_dataset"
	tableID := "test_table"
	t.Run("TableDoesNotExist", func(t *testing.T) {
		ts := localTableStore{}
		want := &googleapi.Error{Code: http.StatusNotFound}
		_, err := ts.getTableMetadata(ctx, datasetID, tableID)
		e, ok := err.(*googleapi.Error)
		if !(ok && e.Code == http.StatusNotFound) {
			t.Logf("Have %v Want %v", e, want)
			t.Fail()
		}
	})
	t.Run("TableExists", func(t *testing.T) {
		ts := localTableStore{}
		s := newTestSchema(t)
		err := ts.createTable(ctx, datasetID, tableID, s)
		if err != nil {
			t.Log(err.Error())
			t.Fail()
		}
		md, err := ts.getTableMetadata(ctx, datasetID, tableID)
		if err != nil {
			t.Logf(err.Error())
			t.Fail()
		}
		if !reflect.DeepEqual(md.Schema, s) {
			t.Logf("Have %v Want %v", md.Schema, s)
			t.Fail()
		}
	})
}

type updateTestCase struct {
	tableID  string
	toUpdate bigquery.TableMetadataToUpdate
	want     *bigquery.TableMetadata
}

func TestUpdateTableThatDoesNotExist(t *testing.T) {
	ctx := context.Background()
	ts := localTableStore{}
	toUpdate := bigquery.TableMetadataToUpdate{}
	want := &googleapi.Error{Code: http.StatusNotFound}
	err := ts.updateTable(ctx, "test_dataset", "dne", toUpdate)
	e, ok := err.(*googleapi.Error)
	if !(ok && e.Code == http.StatusNotFound) {
		t.Logf("Have %v Want %v", e, want)
		t.Fail()
	}
}

func TestUpdateTable(t *testing.T) {
	ctx := context.Background()
	ts := localTableStore{}
	datasetID := "test_dataset"
	s := newTestSchema(t)
	otherS, err := bigquery.InferSchema(otherTestSchema{})
	if err != nil {
		t.Log(err.Error())
		t.Fail()
	}
	cases := []updateTestCase{
		{
			tableID:  "table_noop",
			toUpdate: bigquery.TableMetadataToUpdate{},
			want:     &bigquery.TableMetadata{Schema: s},
		},
		{
			tableID: "table_change_one_thing",
			toUpdate: bigquery.TableMetadataToUpdate{
				Name: "test_name",
			},
			want: &bigquery.TableMetadata{
				Schema: s,
				Name:   "test_name",
			},
		},
		{
			tableID: "table_change_everything",
			toUpdate: bigquery.TableMetadataToUpdate{
				Name:        "test_name",
				Description: "test_desc",
				Schema:      otherS,
			},
			want: &bigquery.TableMetadata{
				Name:        "test_name",
				Description: "test_desc",
				Schema:      otherS,
			},
		},
	}
	for _, c := range cases {
		err := ts.createTable(ctx, datasetID, c.tableID, s)
		if err != nil {
			t.Log(err.Error())
			t.Fail()
		}
		err = ts.updateTable(ctx, datasetID, c.tableID, c.toUpdate)
		if err != nil {
			t.Logf(err.Error())
			t.Fail()
		}
		md, err := ts.getTableMetadata(ctx, datasetID, c.tableID)
		if err != nil {
			t.Log(err.Error())
			t.Fail()
		}
		if !reflect.DeepEqual(md, c.want) {
			t.Logf("Update failed for: %v", c.tableID)
			t.Logf("Have %v Want %v", md, c.want)
			t.Fail()
		}
	}
}
