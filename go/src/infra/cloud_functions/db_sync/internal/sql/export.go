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

// Export synchronously exports Cloud SQL database(s) (or specific table(s)) to
// GCS, returning the operation ID and last known status.
//
// The given HTTP client must be an OAuth2 client for the following scopes:
//  - https://www.googleapis.com/auth/cloud-platform
//  - https://www.googleapis.com/auth/sqlservice.admin
//
// The SQL instance's service account must have permissions to write to the
// given bucket.
func Export(ctx context.Context, hc *http.Client, req ExportRequest) (string, Status, error) {
	if err := req.Validate(); err != nil {
		return "", None, err
	}

	srv, err := sqladmin.New(hc)
	if err != nil {
		return "", None, errors.From(err)
	}

	// Check that:
	//  1. The instance exists.
	//  2. The instance is a read replica (unless explicitly instructed otherwise).
	resp, err := srv.Instances.List(req.Project).Context(ctx).Do()
	if err != nil {
		return "", None, errors.From(err)
	}

	for _, item := range resp.Items {
		if item.Name == req.Instance {
			if item.InstanceType != "READ_REPLICA_INSTANCE" && !req.ExportFromMaster {
				return "", None, status.Errorf(codes.FailedPrecondition, "SQL instance %q is not a read replica and ExportFromMaster not specified", req.Instance)
			}
			break
		}
		return "", None, status.Errorf(codes.NotFound, "SQL instance %q not found", req.Instance)
	}

	// Execute the export. This is an asynchronous operation.
	op, err := srv.Instances.Export(req.Project, req.Instance, &sqladmin.InstancesExportRequest{
		ExportContext: &sqladmin.ExportContext{
			Databases: req.Databases,
			FileType:  "SQL",
			SqlExportOptions: &sqladmin.ExportContextSqlExportOptions{
				MysqlExportOptions: &sqladmin.ExportContextSqlExportOptionsMysqlExportOptions{
					MasterData: func() int64 { // This is an odd API.
						if req.MasterData {
							return 1
						}
						return 2
					}(),
				},
				SchemaOnly: req.SchemaOnly,
				Tables:     req.Tables,
			},
			Uri: fmt.Sprintf("%s/%s", req.Bucket, req.Filename),
		},
	}).Context(ctx).Do()
	if err != nil {
		return "", Unknown, errors.From(err)
	}

	status, err := awaitOperation(ctx, srv, req.Project, op.Name)

	return op.Name, status, err
}

// ExportRequest is a request for an SQL export operation.
type ExportRequest struct {
	// Required.
	Bucket   string // GCS bucket name to export to. Must start with "gs://".
	Filename string // Filename of the export. Must be a .sql or sql.gz file.
	Instance string // SQL instance ID to export from.
	Project  string // GCP project ID containing the SQL instance to export from.

	// Optional.
	ExportFromMaster bool     // Export from a master instance. WARNING: Exports hold a read lock for the duration of the operation.
	Databases        []string // Export only the specified database(s). If not specified, all databses will be exported.
	MasterData       bool     // Export statement(s) required to set up replication.
	SchemaOnly       bool     // Export only the database(s) schema(s).
	Tables           []string // Export only the specified table(s). Table(s) cannot be specified with more than one database.
}

// Validate performs basic validation of an `ExportRequest`.
func (e ExportRequest) Validate() error {
	var errs []string

	if !gcsBucketRE.MatchString(e.Bucket) {
		errs = append(errs, "invalid GCS bucket")
	}

	if !sqlFilenameRE.MatchString(e.Filename) {
		errs = append(errs, "invalid SQL filename")
	}

	if e.Instance == "" {
		errs = append(errs, "unspecified SQL instance")
	}

	if e.Project == "" {
		errs = append(errs, "unspecified GCP project")
	}

	if len(e.Databases) > 1 && len(e.Tables) > 0 {
		errs = append(errs, "tables cannot be specified with more than one database")
	}

	if len(errs) > 0 {
		return status.Errorf(codes.InvalidArgument, "export request invalid with the following error(s): %s", strings.Join(errs, ", "))
	}

	return nil
}
