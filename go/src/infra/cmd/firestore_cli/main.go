// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// package main is a simple CLI wrapper for upserting documents from the command line.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"cloud.google.com/go/firestore"
	"go.chromium.org/luci/common/logging"
)

var (
	collectionID     = flag.String("collection", "", "firestore collection ID")
	delete           = flag.Bool("delete", false, "delete provided document")
	documentID       = flag.String("document-id", "", "firestore document ID")
	firestoreProject = flag.String("firestore-project", "", "GCP project that contains the firestore collection.")
	fromFile         = flag.String("from-file", "", "upload a document from provided the file.")
	get              = flag.Bool("get", false, "print a document to STDOUT.")
)

type setResult struct {
	ID         string    `json:"id"`
	UpdateTime time.Time `json:"update_time"`
}

type client struct {
	c *firestore.CollectionRef
}

func new(ctx context.Context, collectionPath, project string) (*client, error) {
	c, err := firestore.NewClient(ctx, project)
	if err != nil {
		return nil, err
	}

	return &client{
		c: c.Collection(collectionPath),
	}, nil

}

// set creates or if the document already exists overrides a single document in a collection.
func (f *client) set(ctx context.Context, r io.Reader, documentID string) (time.Time, string, error) {
	doc := make(map[string]interface{})
	if err := json.NewDecoder(r).Decode(&doc); err != nil {
		return time.Time{}, "", err
	}

	var dr *firestore.DocumentRef

	if documentID != "" {
		dr = f.c.Doc(documentID)
	} else {
		dr = f.c.NewDoc()
	}

	res, err := dr.Set(ctx, doc)
	if err != nil {
		return time.Time{}, "", err
	}

	return res.UpdateTime, dr.ID, nil
}

// delete a single document.
func (f *client) delete(ctx context.Context, documentID string) error {
	if _, err := f.c.Doc(documentID).Delete(ctx); err != nil {
		return err
	}
	return nil
}

// get a single document.
func (f *client) get(ctx context.Context, documentID string) (map[string]interface{}, error) {
	s, err := f.c.Doc(documentID).Get(ctx)
	if err != nil {
		return nil, err
	}

	doc := s.Data()
	if doc == nil {
		return nil, fmt.Errorf("%s/%s not found", f.c.ID, documentID)
	}
	return doc, nil
}

func main() {
	flag.Parse()

	ctx := context.Background()

	if *collectionID == "" {
		logging.Errorf(ctx, "must supply -collection.")
		os.Exit(1)
	}

	fc, err := new(ctx, *collectionID, *firestoreProject)
	if err != nil {
		log.Fatal(err)
	}

	if *delete {
		if *documentID == "" {
			logging.Errorf(ctx, "must supply -document-id when using -delete flag.")
			os.Exit(1)
		}
		if err := fc.delete(ctx, *documentID); err != nil {
			logging.Errorf(ctx, "could not delete document: %v", err)
			os.Exit(1)
		}
		logging.Infof(ctx, "%q deleted.", *documentID)
		os.Exit(0)
	}

	if *get {
		if *documentID == "" {
			logging.Errorf(ctx, "must supply -document-id when using -get flag.")
			os.Exit(1)
		}

		doc, err := fc.get(ctx, *documentID)
		if err != nil {
			logging.Errorf(ctx, "could not get document: %v", err)
			os.Exit(1)
		}

		b, err := json.MarshalIndent(doc, "", "\t")
		if err != nil {
			logging.Errorf(ctx, "could not marshal document: %v", err)
		}

		fmt.Println(string(b))
		os.Exit(0)
	}

	in := os.Stdin

	if *fromFile != "" {
		f, err := os.OpenFile(*fromFile, os.O_RDONLY, 0755)
		if err != nil {
			logging.Errorf(ctx, "could not open provided file %s: %v", *fromFile, err)
			os.Exit(1)
		}
		defer f.Close()
		in = f
	}

	ts, id, err := fc.set(ctx, in, *documentID)
	if err != nil {
		logging.Errorf(ctx, "could not upsert document: %v", err)
		os.Exit(1)
	}

	res := &setResult{
		ID:         id,
		UpdateTime: ts,
	}

	b, err := json.MarshalIndent(res, "", "\t")
	if err != nil {
		logging.Errorf(ctx, "could not marshal result: %v", err)
		os.Exit(1)
	}
	fmt.Println(string(b))
}
