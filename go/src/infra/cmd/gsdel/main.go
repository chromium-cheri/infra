// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"
)

const bucket = "chromeos-autotest-results"

func main() {
	/*
		f := flag.FlagSet{}
		authF := authcli.Flags{}
		authF.Register(&f, auth.Options{
			Scopes: []string{"https://www.googleapis.com/auth/devstorage.read_write"},
		})
	*/

	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		panic(err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(ctx, time.Second*60)
	defer cancel()

	q := storage.Query{
		Prefix:    "swarming-4e5b8",
		Delimiter: "/",
	}
	if err := q.SetAttrSelection([]string{"Name", "Created"}); err != nil {
		panic(err)
	}
	it := client.Bucket(bucket).Objects(ctx, &q)
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			fmt.Println("That's all folks!")
			break
		}
		if err != nil {
			panic(fmt.Sprintf("Bucket(%q).Objects: %v", bucket, err))
		}
		fmt.Printf("%s: Created %s\n", attrs.Name, attrs.Created.String())
		break
	}
}
