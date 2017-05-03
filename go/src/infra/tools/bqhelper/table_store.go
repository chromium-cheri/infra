// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package bqhelper is a tool for creating and updating BigQuery tables.
package main

import (
	"net/http"

	"cloud.google.com/go/bigquery"
	"golang.org/x/net/context"
	"google.golang.org/api/googleapi"
)

type tableDef struct {
	datasetID string
	tableID   string
	toUpdate  bigquery.TableMetadataToUpdate
}

type tableStore interface {
	getTableMetadata(ctx context.Context, datasetID, tableID string) (*bigquery.TableMetadata, error)
	createTable(ctx context.Context, datasetID, tableID string, option ...bigquery.CreateTableOption) error
	updateTable(ctx context.Context, datasetID, tableID string, toUpdate bigquery.TableMetadataToUpdate) error
}

type bqTableStore struct {
	c *bigquery.Client
}

func errNotFound(e error) bool {
	err, ok := e.(*googleapi.Error)
	return ok && err.Code == http.StatusNotFound
}

func (bq bqTableStore) getTableMetadata(ctx context.Context, datasetID, tableID string) (*bigquery.TableMetadata, error) {
	t := bq.c.Dataset(datasetID).Table(tableID)
	return t.Metadata(ctx)
}

func (bq bqTableStore) createTable(ctx context.Context, datasetID, tableID string, s bigquery.Schema, option ...bigquery.CreateTableOption) error {
	t := bq.c.Dataset(datasetID).Table(tableID)
	return t.Create(ctx, s)
}

func (bq bqTableStore) updateTable(ctx context.Context, datasetID, tableID string, toUpdate bigquery.TableMetadataToUpdate) error {
	t := bq.c.Dataset(datasetID).Table(tableID)
	_, err := t.Update(ctx, toUpdate)
	return err
}
