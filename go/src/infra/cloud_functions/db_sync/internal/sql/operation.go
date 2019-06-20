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
	"log"
	"net/http"
	"sync"
	"time"

	"infra/cloud_functions/db_sync/internal/errors"

	sqladmin "google.golang.org/api/sqladmin/v1beta4"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// OperationStatus retrieves an SQL operation's status.
func OperationStatus(ctx context.Context, hc *http.Client, projectID, operationID string) (Status, error) {
	srv, err := sqladmin.New(hc)
	if err != nil {
		return Unknown, err
	}

	return operationStatus(ctx, srv, projectID, operationID)
}

func operationStatus(ctx context.Context, srv *sqladmin.Service, projectID, operationID string) (Status, error) {
	op, err := srv.Operations.Get(projectID, operationID).Context(ctx).Do()
	if err != nil {
		return Unknown, err
	}

	if s, ok := statuses[op.Status]; ok {
		return s, nil
	}

	return Unknown, status.Errorf(codes.Unknown, "operation \"%s/%s\" has unknown status: %q", projectID, operationID, op.Status)
}

// PollWait ... TODO
func PollWait(t time.Duration) {
	once.Do(func() {
		pollWait = t
	})
}

var (
	once sync.Once
	// pollWait is the amount of time between polling an operation's status.
	pollWait = 1 * time.Minute
)

// awaitOperation blocks until an SQL operation reaches a terminal state.
//
// The operation is polled every 𝑛 minutes, as specified by `pollWait`.
//
// If a non-retryable error is encountered, the polling will stop, and the
// operation's last known status is returned.
func awaitOperation(ctx context.Context, srv *sqladmin.Service, projectID, operationID string) (Status, error) {
	s := Unknown
	t := time.Now()

	var err error

	for s != Done {
		s, err = operationStatus(ctx, srv, projectID, operationID)
		if err != nil {
			if errors.Retryable(err) {
				log.Print(err)
				goto WAIT
			}
			break
		}

		if s == Done {
			log.Printf("Operation \"%s/%s\" complete. Took %v", projectID, operationID, time.Since(t))
			break
		}

	WAIT:
		log.Printf("Operation \"%s/%s\" has status %q after %v.", projectID, operationID, s, time.Since(t))
		log.Printf("Polling again in: %v.", pollWait)
		<-time.After(pollWait)
	}

	return s, err
}
