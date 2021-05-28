// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build !windows

// Package bquploader defines a uploader of BigQuery.
package bquploader

import (
	"context"
	"log"
	"sync"
	"time"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/option"
)

// BqTickUploader uploads records to BigQuery.
type BqTickUploader struct {
	ctx       context.Context
	ticker    *time.Ticker
	wg        sync.WaitGroup
	inserter  *bigquery.Inserter
	recordsMu sync.Mutex // recordsMu protects 'records'.
	records   []interface{}
}

// NewBqTickUploader creates a new BqTickUploader.
func NewBqTickUploader(ctx context.Context, projectID, dataset, tableName string, interval time.Duration, opts ...option.ClientOption) (*BqTickUploader, error) {
	authCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	bq, err := bigquery.NewClient(authCtx, projectID, opts...)
	if err != nil {
		return nil, err
	}
	r := bq.Dataset(dataset).Table(tableName).Inserter()
	log.Printf("BigQuery client created for %s.%s.%s", projectID, dataset, tableName)

	u := &BqTickUploader{
		ctx:      ctx,
		inserter: r,
		ticker:   time.NewTicker(interval),
	}
	u.wg.Add(1)
	go func() {
		defer u.wg.Done()
		for {
			select {
			case <-u.ticker.C:
				u.upload()
			case <-u.ctx.Done():
				// Upload the remaining records before close.
				u.upload()
				return
			}
		}
	}()
	return u, nil
}

// QueueRecord queues a record.
func (u *BqTickUploader) QueueRecord(r interface{}) {
	u.recordsMu.Lock()
	defer u.recordsMu.Unlock()
	u.records = append(u.records, r)
}

// Close closes the uploader and release all resources.
func (u *BqTickUploader) Close() {
	u.wg.Wait()
}

func (u *BqTickUploader) upload() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	toUpload := u.records
	u.recordsMu.Lock()
	u.records = make([]interface{}, 0, 1000)
	u.recordsMu.Unlock()

	if err := u.inserter.Put(ctx, toUpload); err != nil {
		log.Printf("Put record(s) to BigQuery failed: %s", err)
	} else {
		log.Printf("Put %d record(s) to BigQuery", len(toUpload))
	}
}
