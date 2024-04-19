// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package depscache provides deps cache.
package depscache

import (
	"context"
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"go.etcd.io/bbolt"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/proto"

	pb "infra/build/siso/build/depscache/proto"
	"infra/build/siso/o11y/clog"
)

const bucketName = "deps"
const lastAccessedBucketName = "lastAccessed"

// DepsCache is cache of deps.
type DepsCache struct {
	db *bbolt.DB
	eg errgroup.Group
}

// New creates new deps cache in cacheDir.
func New(ctx context.Context, cacheDir string) (*DepsCache, error) {
	err := os.MkdirAll(cacheDir, 0755)
	if err != nil {
		return nil, err
	}
	db, err := bbolt.Open(filepath.Join(cacheDir, "deps_cache.db"), 0644, nil)
	if err != nil {
		return nil, err
	}
	err = db.Update(func(tx *bbolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte(bucketName))
		if err != nil {
			return err
		}
		_, err = tx.CreateBucketIfNotExists([]byte(lastAccessedBucketName))
		return err
	})
	if err != nil {
		cerr := db.Close()
		if cerr != nil {
			clog.Warningf(ctx, "failed to close db: %v", cerr)
		}
		return nil, err
	}
	// TODO: garbage collect. remove old entries by checking lastAccessed?
	cache := &DepsCache{
		db: db,
	}
	return cache, nil
}

// Close closes the deps cache.
func (c *DepsCache) Close(ctx context.Context) error {
	if c == nil || c.db == nil {
		return nil
	}
	clog.Infof(ctx, "closing deps cache db")
	err := c.eg.Wait()
	clog.Infof(ctx, "db wait returns %v", err)
	// TODO: garbage collect. remove old entries by checking lastAccessed?
	return c.db.Close()
}

// Get gets deps inputs for key.
func (c *DepsCache) Get(ctx context.Context, key []byte) ([]string, error) {
	if c == nil || c.db == nil {
		return nil, errors.New("no deps cache")
	}
	r := &pb.Deps{}
	err := c.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(bucketName))
		buf := b.Get(key)
		if buf == nil {
			return fs.ErrNotExist
		}
		err := proto.Unmarshal(buf, r)
		return err
	})
	if err != nil {
		return nil, err
	}
	ts := time.Now()
	c.eg.Go(func() error {
		return c.db.Batch(func(tx *bbolt.Tx) error {
			b := tx.Bucket([]byte(lastAccessedBucketName))
			buf := make([]byte, binary.MaxVarintLen64)
			n := binary.PutVarint(buf, ts.UnixNano())
			return b.Put(key, buf[:n])
		})
	})
	return r.Inputs, nil
}

// Put puts deps inputs for key.
func (c *DepsCache) Put(ctx context.Context, key []byte, inputs []string) error {
	if c == nil || c.db == nil {
		return nil
	}
	r := &pb.Deps{
		Inputs: inputs,
	}
	data, err := proto.Marshal(r)
	if err != nil {
		return err
	}
	ts := time.Now()
	c.eg.Go(func() error {
		return c.db.Batch(func(tx *bbolt.Tx) error {
			b := tx.Bucket([]byte(bucketName))
			err := b.Put(key, data)
			if err != nil {
				return err
			}
			b = tx.Bucket([]byte(lastAccessedBucketName))
			buf := make([]byte, binary.MaxVarintLen64)
			n := binary.PutVarint(buf, ts.UnixNano())
			return b.Put(key, buf[:n])
		})
	})
	return nil
}
