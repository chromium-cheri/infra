// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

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

type firestoreCLI struct {
	c *firestore.CollectionRef
}

func New(ctx context.Context, collectionPath, project string) (*firestoreCLI, error) {
	c, err := firestore.NewClient(ctx, project)
	if err != nil {
		return nil, err
	}

	return &firestoreCLI{
		c: c.Collection(collectionPath),
	}, nil

}

func (f *firestoreCLI) Set(ctx context.Context, r io.Reader, documentID *string) (string, error) {
	doc := make(map[string]interface{})
	if err := json.NewDecoder(r).Decode(&doc); err != nil {
		return "", err
	}

	var dr *firestore.DocumentRef

	if documentID != nil {
		dr = f.c.Doc(*documentID)
	} else {
		dr = f.c.NewDoc()
	}

	_, err := dr.Set(ctx, doc)
	if err != nil {
		return "", nil
	}
	return dr.ID, nil
}

func (f *firestoreCLI) Delete(ctx context.Context, documentID *string) error {
	if _, err := f.c.Doc(*documentID).Delete(ctx); err != nil {
		return err
	}
	return nil
}

func (f *firestoreCLI) Get(ctx context.Context, documentID *string) (map[string]interface{}, error) {
	s, err := f.c.Doc(*documentID).Get(ctx)
	if err != nil {
		return nil, err
	}

	doc := s.Data()
	if doc == nil {
		return nil, fmt.Errorf("%s/%s not found", f.c.ID, *documentID)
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

	fc, err := New(ctx, *collectionID, *firestoreProject)
	if err != nil {
		log.Fatal(err)
	}

	if *delete {
		if documentID == nil {
			logging.Errorf(ctx, "must supply -document-id when using -delete flag.")
			os.Exit(1)
		}
		if err := fc.Delete(ctx, documentID); err != nil {
			logging.Errorf(ctx, "could not delete document: %v", err)
			os.Exit(1)
		}
		logging.Infof(ctx, "%q deleted.", *documentID)
		os.Exit(0)
	}

	if *get {
		if documentID == nil {
			logging.Errorf(ctx, "must supply -document-id when using -get flag.")
			os.Exit(1)
		}

		doc, err := fc.Get(ctx, documentID)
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

	id, err := fc.Set(ctx, in, documentID)
	if err != nil {
		logging.Errorf(ctx, "could not upsert document: %v", err)
		os.Exit(1)
	}
	b, err := json.MarshalIndent(
		struct {
			ID string `json:"id"`
		}{ID: id}, "", "\t")
	if err != nil {
		logging.Errorf(ctx, "could not marshal result: %v", err)
		os.Exit(1)
	}
	fmt.Println(string(b))
}
