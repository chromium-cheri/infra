// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package bucket_services

import (
	"context"
	"fmt"
	"log"
	"strings"

	"cloud.google.com/go/storage"
	"github.com/golang/protobuf/jsonpb"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"

	"infra/cros/satlab/common/utils/collection"
)

// BucketConnector is an object for connecting the GCS bucket storage.
type BucketConnector struct {
	// a client for interacting with Google Cloud Storage
	client *storage.Client
	// a bucketName which bucket we want to get the information
	bucketName string
}

// New sets up the storage client and returns a BucketConnector.
// The service account is set in the global environment.
//
// string bucketName config which bucket we want to connect with in later functions.
func New(ctx context.Context, bucketName string) (IBucketServices, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	return &BucketConnector{
		client:     client,
		bucketName: bucketName,
	}, nil
}

// getPartialObjectPath returns the partial blobs for given prefix and delimiter.
//
// string prefix is the prefix filter to query objects.
// string delimiter Objects whose names, aside from the prefix, contain delimiter will have their name,
// truncated after the delimiter.
func (b *BucketConnector) getPartialObjectPath(ctx context.Context, prefix string, delimiter string, f func(obj *storage.ObjectAttrs) (string, error)) ([]string, error) {
	bucket := b.client.Bucket(b.bucketName)
	iter := bucket.Objects(ctx, &storage.Query{Prefix: prefix, Delimiter: delimiter})

	return collection.Collect(iter.Next, f)
}

// IsBucketInAsia returns boolean. Check the given bucket is in asia.
func (b *BucketConnector) IsBucketInAsia(ctx context.Context) (bool, error) {
	bucket := b.client.Bucket(b.bucketName)
	attrs, err := bucket.Attrs(ctx)
	if err != nil {
		return false, err
	}

	return strings.Index(strings.ToLower(attrs.Location), "asia") != -1, nil
}

// GetMilestones returns all milestones from the bucket by given board.
//
// string board the board name we want to use as a filter.
func (b *BucketConnector) GetMilestones(ctx context.Context, board string) ([]string, error) {
	prefix := fmt.Sprintf("%s-release/R", board)
	rawData, err := b.getPartialObjectPath(ctx, prefix, "-", func(obj *storage.ObjectAttrs) (string, error) {
		return obj.Prefix, nil
	})
	if err != nil {
		return nil, err
	}

	res := make([]string, len(rawData))
	for idx, item := range rawData {
		res[idx] = item[len(prefix) : len(item)-1]
	}

	return res, nil
}

// GetBuilds returns all build versions from the bucket by given board and milestone.
//
// string board the board name we want to use as a filter.
// string milestone the milestone we want to use as a filter.
func (b *BucketConnector) GetBuilds(ctx context.Context, board string, milestone int32) ([]string, error) {
	releasePrefix := fmt.Sprintf("%s-release/R%d-", board, milestone)
	releaseRawData, err := b.getPartialObjectPath(ctx, releasePrefix, "/", func(obj *storage.ObjectAttrs) (string, error) {
		return obj.Prefix, nil
	})
	if err != nil {
		return nil, err
	}

	localPrefix := fmt.Sprintf("%s-local/R%d-", board, milestone)
	localRawData, err := b.getPartialObjectPath(ctx, localPrefix, "/", func(obj *storage.ObjectAttrs) (string, error) {
		return obj.Prefix, nil
	})

	var res []string

	for _, item := range releaseRawData {
		res = append(res, item[len(releasePrefix):len(item)-1])
	}

	for _, item := range localRawData {
		res = append(res, item[len(localPrefix):len(item)-1])
	}

	return res, nil
}

// ListTestplans list all testplan json in partner bucket under a `testplans` folder
func (b *BucketConnector) ListTestplans(ctx context.Context) ([]*TestPlan, error) {
	d := "testplans/"
	rawData, err := b.getPartialObjectPath(ctx, d, "*.json", func(obj *storage.ObjectAttrs) (string, error) {
		return obj.Name, nil
	})
	if err != nil {
		return nil, err
	}

	var res = make([]*TestPlan, 0, len(rawData))

	for _, r := range rawData {
		if strings.HasSuffix(r, "json") {
			rc, err := b.client.Bucket(b.bucketName).Object(r).NewReader(ctx)
			if err != nil {
				return nil, err
			}

			tp := &test_platform.Request_TestPlan{}
			err = jsonpb.Unmarshal(rc, tp)
			// After converting the buffer to json, we close the reader
			rErr := rc.Close()
			if rErr != nil {
				// Skip reader close error. We can't do anything here.
				// We can log the error
				log.Printf("close reader, got an error: %v", rErr)
			}
			if err != nil {
				// Skip the json file we can not decode, we log the error message here
				log.Printf("can't parse the test plan {%s} json, got an error {%v}\n", r, err)
				continue
			}

			name := r
			if n, ok := strings.CutPrefix(r, d); ok {
				name = n
			}
			res = append(res, &TestPlan{
				Name: name,
				Plan: tp,
			})
		}
	}

	return res, nil
}

// Close to close the client connection.
func (b *BucketConnector) Close() error {
	return b.client.Close()
}
