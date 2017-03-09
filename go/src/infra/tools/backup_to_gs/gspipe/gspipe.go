package gspipe

import (
	"context"

	"cloud.google.com/go/storage"
)

// NewWriter creates and returns a new storage.Writer for the
// given bucket and object name
func NewWriter(bucket, name string) (*storage.Writer, error) {
	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}

	bkt := client.Bucket(bucket)
	obj := bkt.Object(name)

	return obj.NewWriter(ctx), nil
}
