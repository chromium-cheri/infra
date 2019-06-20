// Copyright 2019 The Chromium Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package sql_test

import (
	"context"
	"fmt"
	"log"

	"infra/cloud_functions/db_sync/internal/sql"

	"golang.org/x/oauth2/google"
)

func ExampleImport() {
	ctx := context.Background()

	client, err := google.DefaultClient(ctx,
		"https://www.googleapis.com/auth/cloud-platform",
		"https://www.googleapis.com/auth/sqlservice.admin",
	)
	if err != nil {
		log.Fatal(err)
	}

	id, status, err := sql.Import(ctx, client, sql.ImportRequest{
		Bucket:   "gs://my-bucket",
		Database: "my-database",
		Filename: "export.sql.gz",
		Instance: "master-1",
		Project:  "my-project",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Import %q has a status of %q\n", id, status)
}
