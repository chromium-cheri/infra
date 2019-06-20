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

package sql

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"infra/cloud_functions/db_sync/internal/errors"

	sqladmin "google.golang.org/api/sqladmin/v1beta4"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Import sychronously imports Cloud SQL database(s) from GCS, returning the
// operation ID and last known status.
//
// The given HTTP client must be an OAuth2 client for the following scopes:
//  - https://www.googleapis.com/auth/cloud-platform
//  - https://www.googleapis.com/auth/sqlservice.admin
//
// The SQL instance's service account must have permissions to read from the
// given bucket.
func Import(ctx context.Context, hc *http.Client, req ImportRequest) (string, Status, error) {
	if err := req.Validate(); err != nil {
		return "", None, err
	}

	srv, err := sqladmin.New(hc)
	if err != nil {
		return "", None, errors.From(err)
	}

	resp, err := srv.Instances.List(req.Project).Context(ctx).Do()
	if err != nil {
		return "", None, errors.From(err)
	}

	// Check that:
	//  1. The instance exists.
	//  2. The instance is a master.
	for _, item := range resp.Items {
		if item.Name == req.Instance {
			if item.InstanceType != "CLOUD_SQL_INSTANCE" {
				return "", None, status.Errorf(codes.FailedPrecondition, "SQL instance %q is not a master", req.Instance)
			}
			break
		}
		return "", None, status.Errorf(codes.NotFound, "SQL instance %q not found", req.Instance)
	}

	// Execute the import. This is an asynchronous operation.
	op, err := srv.Instances.Import(req.Project, req.Instance, &sqladmin.InstancesImportRequest{
		ImportContext: &sqladmin.ImportContext{
			Database: req.Database,
			FileType: "SQL",
			Uri:      fmt.Sprintf("%s/%s", req.Bucket, req.Filename),
		},
	}).Context(ctx).Do()
	if err != nil {
		return "", Unknown, errors.From(err)
	}

	status, err := awaitOperation(ctx, srv, req.Project, op.Name)

	return op.Name, status, nil
}

// ImportRequest is a request for an SQL import operation.
type ImportRequest struct {
	// Required.
	Bucket   string // GCS bucket name to import from. Must start with "gs://".
	Filename string // Filename of the export, of which to import. Must be a .sql or sql.gz file.
	Instance string // SQL instance ID to import into.
	Project  string // GCP project ID containing the SQL instance to import into.

	// Optional.
	Database string // Import into the specified database. Only required if the import file does not specify a database.
}

// Validate performs basic validation on an `ImportRequest`.
func (i ImportRequest) Validate() error {
	var errs []string

	if !gcsBucketRE.MatchString(i.Bucket) {
		errs = append(errs, "invalid GCS bucket")
	}

	if !sqlFilenameRE.MatchString(i.Filename) {
		errs = append(errs, "invalid SQL filename")
	}

	if i.Instance == "" {
		errs = append(errs, "unspecified SQL instance")
	}

	if i.Project == "" {
		errs = append(errs, "unspecified GCP project")
	}

	if len(errs) > 0 {
		return status.Errorf(codes.InvalidArgument, "import request invalid with the following error(s): %s", strings.Join(errs, ", "))
	}

	return nil
}
