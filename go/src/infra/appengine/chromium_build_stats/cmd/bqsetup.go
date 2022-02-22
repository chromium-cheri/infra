// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"infra/appengine/chromium_build_stats/ninjalog"
)

var (
	project    = flag.String("project", "", "project ID setup BigQuery table & transfer config for ninja log")
	table      = flag.String("table", "", "table name used to store ninja log")
	initialize = flag.Bool("initialize", false, "DANGEROUS: This re-creates BigQuery table if set.")
)

func main() {
	flag.Parse()
	ctx := context.Background()

	if *initialize {
		fmt.Printf("You are re-creating table %s in project %s.\n", *table, *project)
		fmt.Printf("Enter %s.%s to confirm: ", *project, *table)
		var projTable string
		fmt.Scan(&projTable)

		if projTable != *project+"."+*table {
			fmt.Printf("wrong project/table pair is given: `%s`\n", projTable)
			os.Exit(1)
		}

		if err := ninjalog.CreateBQTable(ctx, *project, *table); err != nil {
			log.Fatalf("failed to create BigQuery table for project %s table %s: %v", *project, *table, err)
		}
	} else {
		if err := ninjalog.UpdateBQTable(ctx, *project, *table); err != nil {
			log.Fatalf("failed to update BigQuery table for project %s table %s: %v", *project, *table, err)
		}
	}

	if _, err := ninjalog.CreateTransferConfig(ctx, *project, *table); err != nil {
		log.Fatalf("failed to create BigQuery transfer for project %s table %s: %v", *project, *table, err)
	}
}
