// found in the LICENSE file.
package bucket_services

import (
	"context"
	"fmt"
	"io"
	"log"
	"strings"

	"cloud.google.com/go/storage"
	"github.com/golang/protobuf/jsonpb"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"

	"infra/cros/satlab/common/utils/collection"
)

type getDataFromObject = func(obj *storage.ObjectAttrs) (string, error)

type iBucketService interface {
	queryObjects(
		ctx context.Context,
		bucket *storage.BucketHandle,
		q *storage.Query,
		f getDataFromObject,
	) ([]string, error)

	readObjectContent(ctx context.Context, client *storage.Client, bucket, name string) (io.ReadCloser, error)

	getBucket(client *storage.Client, bucket string) *storage.BucketHandle
}

type bucketService struct{}

func (b *bucketService) queryObjects(ctx context.Context, bucket *storage.BucketHandle, q *storage.Query, f getDataFromObject) ([]string, error) {
	iter := bucket.Objects(ctx, q)

	return collection.Collect(iter.Next, f)
}

func (b *bucketService) readObjectContent(ctx context.Context, client *storage.Client, bucket, name string) (io.ReadCloser, error) {
	return client.Bucket(bucket).Object(name).NewReader(ctx)
}

func (b *bucketService) getBucket(client *storage.Client, bucket string) *storage.BucketHandle {
	return client.Bucket(bucket)
}

// BucketConnector is an object for connecting the GCS bucket storage.
type BucketConnector struct {
	// a client for interacting with Google Cloud Storage
	client *storage.Client
	// a bucketName which bucket we want to get the information
	bucketName string
	// services the interface that provides the bucket services
	services iBucketService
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
		services:   &bucketService{},
	}, nil
}

func getPartialObjectPath(obj *storage.ObjectAttrs) (string, error) {
	return obj.Prefix, nil
}

func getPartialObjectQuery(prefix, delimiter string) *storage.Query {
	return &storage.Query{Prefix: prefix, Delimiter: delimiter}
}

// IsBucketInAsia returns boolean. Check the given bucket is in asia.
func (b *BucketConnector) IsBucketInAsia(ctx context.Context) (bool, error) {
	attrs, err := b.services.getBucket(b.client, b.bucketName).Attrs(ctx)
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
	rawData, err := b.services.queryObjects(
		ctx,
		b.services.getBucket(b.client, b.bucketName),
		getPartialObjectQuery(prefix, "-"),
		getPartialObjectPath,
	)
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
	releaseRawData, err := b.services.queryObjects(
		ctx,
		b.services.getBucket(b.client, b.bucketName),
		getPartialObjectQuery(releasePrefix, "/"),
		getPartialObjectPath,
	)
	if err != nil {
		return nil, err
	}

	localPrefix := fmt.Sprintf("%s-local/R%d-", board, milestone)
	localRawData, err := b.services.queryObjects(
		ctx,
		b.services.getBucket(b.client, b.bucketName),
		getPartialObjectQuery(localPrefix, "/"),
		getPartialObjectPath,
	)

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
func (b *BucketConnector) ListTestplans(ctx context.Context, cursor string, size int, filenameOnly bool) (*TestPlanData, error) {
	d := "testplans/"
	q := getPartialObjectQuery(d, "*.json")

	if cursor != "" {
		q.StartOffset = cursor
	}

	rawData, err := b.services.queryObjects(
		ctx,
		b.services.getBucket(b.client, b.bucketName),
		q,
		func(obj *storage.ObjectAttrs) (string, error) {
			return obj.Name, nil
		},
	)
	if err != nil {
		return nil, err
	}

	var res = make([]*PlanData, 0, size)
	c := 0
	cr := ""
	for _, r := range rawData {
		if strings.HasSuffix(r, "json") {
			if c == size {
				cr = r
				break
			}

			var tp test_platform.Request_TestPlan
			if !filenameOnly {
				rc, err := b.services.readObjectContent(ctx, b.client, b.bucketName, r)
				if err != nil {
					return nil, err
				}

				err = jsonpb.Unmarshal(rc, &tp)
				if err != nil {
					// Skip the json file we can not decode, we log the error message here
					log.Printf("can't parse the test plan {%s} json, got an error {%v}\n", r, err)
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

			name, _ := strings.CutPrefix(r, d)
			res = append(res, &PlanData{
				Name: name,
				Plan: &tp,
			})
			c += 1
		}
	}

	return &TestPlanData{
		Plans:  res,
		Cursor: cr,
	}, nil
}

// Close to close the client connection.
func (b *BucketConnector) Close() error {
	return b.client.Close()
}
