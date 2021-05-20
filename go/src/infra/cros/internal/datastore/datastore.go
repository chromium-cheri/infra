// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastore

import (
	"context"
	"fmt"
	"os"

	"infra/cros/internal/env"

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

const (
	cloudCredsVar     = "GOOGLE_APPLICATION_CREDENTIALS"
	cloudCredsBotPath = "/creds/service_accounts/service-account-chromeos.json"
	authErrorMsg      = "You are not running on a bot and GOOGLE_APPLICATION_CREDENTIALS " +
		"is not set. To use this module locally, please follow the instructions in " +
		"this package's README."
)

// NewClient creates a new ProdClient for the given client.
func NewClient(ctx context.Context, project string) (*ProdClient, error) {
	googleAppCreds := os.Getenv(cloudCredsVar)
	if googleAppCreds == "" {
		if !env.RunningOnBot() {
			return nil, fmt.Errorf(authErrorMsg)
		} else {
			// Credentials exist in a known location on bots.
			os.Setenv(cloudCredsVar, cloudCredsBotPath)
		}
	}

	client, err := firestore.NewClient(ctx, project)
	if err != nil {
		return nil, err
	}
	return &ProdClient{
		client: client,
	}, nil
}

// Close performs necessary teardown for the client.
func (p *ProdClient) Close() {
	p.client.Close()
}

// Set a key value pair in the specified collection.
func (p *ProdClient) Set(ctx context.Context, collection, key string, value interface{}, opts ...firestore.SetOption) error {
	_, err := p.client.Collection(collection).Doc(key).Set(ctx, value, opts...)
	return err
}

// SetNested sets a value for a key nested under another key.
func (p *ProdClient) SetNested(ctx context.Context, collection, key1, key2 string, value interface{}, opts ...firestore.SetOption) error {
	val := map[string]interface{}{key2: value}
	opts = append(opts, firestore.MergeAll)
	_, err := p.client.Collection(collection).Doc(key1).Set(ctx, val, opts...)
	return err
}

// Get gets a value for a given key.
func (p *ProdClient) Get(ctx context.Context, collection, key string) (map[string]interface{}, error) {
	result, err := p.client.Collection(collection).Doc(key).Get(ctx)
	if err != nil {
		return nil, err
	}
	return result.Data(), nil
}
