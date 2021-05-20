// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastore

import (
	"context"

	"cloud.google.com/go/firestore"
)

type Client interface {
	Close()
	Set(ctx context.Context, collection, key string, value interface{}, opts ...firestore.SetOption) error
	SetNested(ctx context.Context, collection, key1, key2 string, value interface{}, opts ...firestore.SetOption) error
	Get(ctx context.Context, collection, key string) (map[string]interface{}, error)
}

type ProdClient struct {
	client *firestore.Client
}

// NewClient creates a new ProdClient for the given client.
func NewClient(ctx context.Context, project string) (*ProdClient, error) {
	client, err := firestore.NewClient(ctx, project)
	if err != nil {
		return nil, err
	}
	return &ProdClient{
		client: client,
	}, nil
}

func (p *ProdClient) Close() {
	p.client.Close()
}

func (p *ProdClient) Set(ctx context.Context, collection, key string, value interface{}, opts ...firestore.SetOption) error {
	_, err := p.client.Collection(collection).Doc(key).Set(ctx, value, opts...)
	return err
}

func (p *ProdClient) SetNested(ctx context.Context, collection, key1, key2 string, value interface{}, opts ...firestore.SetOption) error {
	val := map[string]interface{}{key2: value}
	opts = append(opts, firestore.MergeAll)
	_, err := p.client.Collection(collection).Doc(key1).Set(ctx, val, opts...)
	return err
}

func (p *ProdClient) Get(ctx context.Context, collection, key string) (map[string]interface{}, error) {
	result, err := p.client.Collection(collection).Doc(key).Get(ctx)
	if err != nil {
		return nil, err
	}
	return result.Data(), nil
}
