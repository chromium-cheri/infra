// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"flag"
	"io/ioutil"
	"log"
	"os"

	"cloud.google.com/go/bigquery"
	"github.com/golang/protobuf/proto"
	"golang.org/x/net/context"
)

func bqSchema(fields []*FieldSchema) bigquery.Schema {
	var s bigquery.Schema
	for _, f := range fields {
		s = append(s, bqField(f))
	}
	return s
}

func bqField(f *FieldSchema) *bigquery.FieldSchema {
	fs := &bigquery.FieldSchema{
		Name:        f.Name,
		Description: f.Description,
		Type:        bigquery.FieldType(f.Type),
		Repeated:    f.Repeated,
		Required:    f.Required,
	}
	if fs.Type == bigquery.RecordFieldType {
		fs.Schema = bqSchema(f.Schema)
	}
	return fs
}

func tableDefs(r []byte) *TableDef {
	td := &TableDef{}
	err := proto.UnmarshalText(string(r), td)
	if err != nil {
		log.Fatal(err)
	}
	return td
}

func updateFromTableDef(ctx context.Context, ts tableStore, td *TableDef) error {
	_, err := ts.getTableMetadata(ctx, td.DatasetID, td.TableID)
	if errNotFound(err) {
		err = ts.createTable(ctx, td.DatasetID, td.TableID)
		if err != nil {
			return err
		}
	}
	md := bigquery.TableMetadataToUpdate{
		Name:        td.Name,
		Description: td.Description,
		Schema:      bqSchema(td.Fields),
	}
	err = ts.updateTable(ctx, td.DatasetID, td.TableID, md)
	return err
}

func main() {
	dry := flag.Bool("dry-run", false, "Only performs non-mutating operations; logs what would happen otherwise")
	flag.Parse()
	file := flag.Arg(0)
	if file == "" {
		log.Fatal("Missing arg: file path for schema to add/update")
	}
	in, err := ioutil.ReadFile(file)
	if err != nil {
		log.Fatal(err)
	}
	td := tableDefs(in)

	ctx := context.Background()
	c, err := bigquery.NewClient(ctx, "chrome-infra-events")
	if err != nil {
		log.Fatal(err)
	}
	var ts tableStore
	ts = bqTableStore{c}
	if *dry {
		ts = dryRunTableStore{ts: ts, w: os.Stdout}
	}

	err = updateFromTableDef(ctx, ts, td)
	if err != nil {
		log.Fatal(err)
	}
}
