// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastore

import (
	"context"
	"errors"
	"fmt"

	"cloud.google.com/go/datastore"
	"go.chromium.org/luci/common/logging"
)

var (
	ConnectionError        = errors.New("Connection error")
	InvalidKeyError        = errors.New("Invalid key")
	InvalidEntityTypeError = errors.New("Invalid entity type")
	EntityNotFoundError    = errors.New("Entity not found for given key")
	InternalError          = errors.New("Internal error")
)

type Client struct {
	datastoreClient *datastore.Client
}

func (c *Client) Init(ctx context.Context, cloudProject string) error {
	datastoreClient, err := datastore.NewClient(ctx, cloudProject)
	if err != nil {
		logging.Errorf(ctx, "Datastore connection cannot be established: %s", err)
		return ConnectionError
	}
	c.datastoreClient = datastoreClient
	return nil
}

// Get is a wrapper over datastore's Get method.
// See https://github.com/googleapis/google-cloud-go/blob/datastore/v1.13.0/datastore/datastore.go
// Arguments ancestorEntity and ancestorKey are optional.
func (c *Client) Get(ctx context.Context, entity interface{}, key interface{}, ancestorEntity interface{}, ancestorKey interface{}, dst interface{}) error {
	var ancestorKeyLiteral *datastore.Key
	if ancestorKey != nil {
		switch ancestorKey.(type) {
		case string:
			ancestorKeyLiteral = datastore.NameKey(ancestorEntity.(string), ancestorKey.(string), nil)
		case int64:
			ancestorKeyLiteral = datastore.IDKey(ancestorEntity.(string), ancestorKey.(int64), nil)
		default:
			return errors.New(fmt.Sprintf("%s: AncestorKey should be a string or int64", InvalidKeyError.Error()))
		}
	}

	var keyLiteral *datastore.Key
	switch key.(type) {
	case string:
		keyLiteral = datastore.NameKey(entity.(string), fmt.Sprintf("%v", key), ancestorKeyLiteral)
	case int64:
		keyLiteral = datastore.IDKey(entity.(string), key.(int64), ancestorKeyLiteral)
	default:
		return errors.New(fmt.Sprintf("%s: Key should be a string or int64", InvalidKeyError.Error()))
	}
	err := c.datastoreClient.Get(ctx, keyLiteral, dst)
	if err != nil {
		if err == datastore.ErrInvalidEntityType {
			return errors.New(fmt.Sprintf("%s: The dst argument is likely an invalid type", InvalidEntityTypeError))
		}
		if err == datastore.ErrInvalidKey {
			return errors.New(fmt.Sprintf("%s", InvalidKeyError))
		}
		if err == datastore.ErrNoSuchEntity {
			return errors.New(fmt.Sprintf("%s", EntityNotFoundError))
		}
		logging.Errorf(ctx, "Error fetching %s: %s", entity, err)
		return InternalError
	}
	return nil
}
