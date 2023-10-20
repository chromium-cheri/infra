// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package bucket_services

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"strings"

	"cloud.google.com/go/storage"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
	"google.golang.org/protobuf/encoding/protojson"

	"infra/cros/satlab/common/site"
	"infra/cros/satlab/common/utils/collection"
	pb "infra/cros/satlab/satlabrpcserver/proto"
)

type getDataFromObject = func(obj *storage.ObjectAttrs) (string, error)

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
	client, err := storage.NewClient(ctx, option.WithCredentialsFile(site.GetServiceAccountPath()))
	if err != nil {
		return nil, fmt.Errorf("storage.NewClient: %w", err)
	}

	return &BucketConnector{
		client:     client,
		bucketName: bucketName,
	}, nil
}

func getPartialObjectPath(obj *storage.ObjectAttrs) (string, error) {
	return obj.Prefix, nil
}

// QueryObjects query objects from the bucket
func (b *BucketConnector) QueryObjects(ctx context.Context, q *storage.Query) iObjectIterator {
	iter := b.client.Bucket(b.bucketName).Objects(ctx, q)
	return iter
}

// ReadObject read the object content by the given name
func (b *BucketConnector) ReadObject(ctx context.Context, name string) (io.ReadCloser, error) {
	return b.client.Bucket(b.bucketName).Object(name).NewReader(ctx)
}

// IsBucketInAsia returns boolean. Check the given bucket is in asia.
func (b *BucketConnector) IsBucketInAsia(ctx context.Context) (bool, error) {
	attrs, err := b.client.Bucket(b.bucketName).Attrs(ctx)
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
	q := &storage.Query{Prefix: prefix, Delimiter: "-"}
	// We don't need other fields here because
	// the field `Prefix` we need already included.
	q.SetAttrSelection([]string{"Name"})
	rawData := b.QueryObjects(ctx, q)
	data, err := collection.Collect(rawData.Next, getPartialObjectPath)
	if err != nil {
		return nil, err
	}

	res := make([]string, 0, len(data))
	for _, item := range data {
		res = append(res, item[len(prefix):len(item)-1])
	}

	return res, nil
}

// GetBuilds returns all build versions from the bucket by given board and milestone.
//
// string board the board name we want to use as a filter.
// string milestone the milestone we want to use as a filter.
func (b *BucketConnector) GetBuilds(ctx context.Context, board string, milestone int32) ([]string, error) {
	releasePrefix := fmt.Sprintf("%s-release/R%d-", board, milestone)
	q := &storage.Query{Prefix: releasePrefix, Delimiter: "/"}
	// We don't need other fields here because
	// the field `Prefix` we need already included.
	q.SetAttrSelection([]string{"Name"})
	releaseRawData := b.QueryObjects(ctx, q)
	releaseData, err := collection.Collect(releaseRawData.Next, getPartialObjectPath)
	if err != nil {
		return nil, err
	}

	localPrefix := fmt.Sprintf("%s-local/R%d-", board, milestone)
	q = &storage.Query{Prefix: localPrefix, Delimiter: "/"}
	// We don't need other fields here because
	// the field `Prefix` we need already included.
	q.SetAttrSelection([]string{"Name"})
	localRawData := b.QueryObjects(ctx, q)
	localData, err := collection.Collect(localRawData.Next, getPartialObjectPath)
	if err != nil {
		return nil, err
	}

	var res []string

	for _, item := range releaseData {
		res = append(res, item[len(releasePrefix):len(item)-1])
	}

	for _, item := range localData {
		res = append(res, item[len(localPrefix):len(item)-1])
	}

	return res, nil
}

var DefaultPageSize = 10

// ListTestplans list all testplan json in partner bucket under a `testplans` folder
func (b *BucketConnector) ListTestplans(ctx context.Context, pageToken string, pageSize int, fetchData bool) (*pb.ListTestPlansResponse, error) {
	size := DefaultPageSize
	if pageSize > 0 && pageSize < size {
		size = pageSize
	}
	return innerListTestplans(ctx, b, pageToken, size, fetchData)
}

func innerListTestplans(ctx context.Context, c IBucketServices, pageToken string, pageSize int, fetchData bool) (*pb.ListTestPlansResponse, error) {
	d := "testplans/"
	q := &storage.Query{Prefix: d, Delimiter: "*.json"}
	q.SetAttrSelection([]string{"Name"})
	rawData := c.QueryObjects(ctx, q)

	res := []*pb.TestPlanData{}
	count := 0
	token := ""
	for {
		item, err := rawData.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		if strings.HasSuffix(item.Name, "json") {
			tp := &test_platform.Request_TestPlan{}
			if count == pageSize {
				token = item.Name
				break
			}

			if fetchData {
				rc, err := c.ReadObject(ctx, item.Name)
				if err != nil {
					return nil, err
				}

				var buf = new(bytes.Buffer)
				_, err = buf.ReadFrom(rc)
				if err != nil {
					// Skip the json file we can not read, we log the error message here
					log.Printf("can't read the test plan {%s}, got an error {%v}\n", item.Name, err)
					continue
				}

				err = protojson.Unmarshal(buf.Bytes(), tp)
				if err != nil {
					// Skip the json file we can not decode, we log the error message here
					log.Printf("can't parse the test plan {%s} json, got an error {%v}\n", item.Name, err)
					continue
				}

				// After converting the buffer to json, we close the reader
				rErr := rc.Close()
				if rErr != nil {
					// Skip reader close error. We can't do anything here.
					// We can log the error
					log.Printf("close reader, got an error: %v", rErr)
				}
			}

			name, _ := strings.CutPrefix(item.Name, d)
			res = append(res, &pb.TestPlanData{
				Name: name,
				Plan: tp,
			})
			count += 1
		}

	}

	return &pb.ListTestPlansResponse{NextPageToken: token, Plans: res}, nil
}

// Close to close the client connection.
func (b *BucketConnector) Close() error {
	return b.client.Close()
}
