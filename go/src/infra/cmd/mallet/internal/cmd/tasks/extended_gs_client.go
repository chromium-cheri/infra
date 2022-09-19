// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"context"

	"cloud.google.com/go/storage"
	"go.chromium.org/luci/common/errors"
)

const (
	invalid   = 0
	keepGoing = 1
	done      = 2
)

// extendedGSClient is an extended storage client.
type extendedGSClient struct {
	*storage.Client
}

// NewExtendedGSClient takes a Google Storage client and returns a wrapped version.
//
// A wrapped Google Storage client, much like the raw client it wraps, is intended to be
// a long-lived object. For that reason, we return an error value as well to make error handling
// more obvious at the call site.
func NewExtendedGSClient(client *storage.Client) (*extendedGSClient, error) {
	if client == nil {
		return nil, errors.New("new extended gs client: wrapped client cannot be nil")
	}
	return &extendedGSClient{client}, nil
}

type lsResult func() (*storage.ObjectAttrs, int32, error)

func (e *extendedGSClient) ls(ctx context.Context, bucket string, prefix string) lsResult {
	query := &storage.Query{
		Delimiter: "/",
		Prefix:    prefix,
	}
	objectIterator := e.Bucket(bucket).Objects(ctx, query)
	res := func() (*storage.ObjectAttrs, int32, error) {
		objectAttrs, err := objectIterator.Next()
		if err != nil {
			if errors.Is(err, storage.ErrObjectNotExist) {
				return nil, done, err
			}
			return nil, invalid, err
		}
		return objectAttrs, keepGoing, nil
	}
	return res
}
