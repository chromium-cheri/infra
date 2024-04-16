// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scandeps

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"go.etcd.io/bbolt"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/proto"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/reapi/digest"
	pb "infra/build/siso/scandeps/proto"
)

const bucketName = "scanResults"

type Cache struct {
	db *bbolt.DB
	eg errgroup.Group
	// TODO: iometrics
}

// NewCache returns a scanResults cache.
func NewCache(ctx context.Context, dir string) (*Cache, error) {
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return nil, err
	}
	db, err := bbolt.Open(filepath.Join(dir, "scan_cache.db"), 0644, nil)
	if err != nil {
		return nil, err
	}
	err = db.Update(func(tx *bbolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte(bucketName))
		return err
	})
	if err != nil {
		return nil, err
	}
	// TODO: garbage collect?
	cache := &Cache{
		db: db,
	}
	return cache, nil
}

// Close closes the cache.
func (c *Cache) Close(ctx context.Context) error {
	if c == nil || c.db == nil {
		return nil
	}
	clog.Infof(ctx, "closing scan cache db")
	err := c.eg.Wait()
	clog.Infof(ctx, "db wait returns %v", err)
	// TODO: garbage collect?
	return c.db.Close()
}

func (c *Cache) scanResult(ctx context.Context, d digest.Digest) (*scanResult, error) {
	if c == nil || c.db == nil {
		return nil, errors.New("no scan cache")
	}
	r := &pb.ScanResult{}
	err := c.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(bucketName))
		buf := b.Get([]byte(d.String()))
		if buf == nil {
			return fs.ErrNotExist
		}
		err := proto.Unmarshal(buf, r)
		return err
	})
	if err != nil {
		return nil, err
	}
	sr := &scanResult{
		includes: r.Includes,
		defines:  make(map[string][]string),
	}
	for _, def := range r.Defines {
		sr.defines[def.MacroName] = def.MacroValues
	}
	return sr, nil
}

func (c *Cache) setScanResult(ctx context.Context, d digest.Digest, sr *scanResult) error {
	if c == nil || c.db == nil {
		return nil
	}
	r := &pb.ScanResult{
		Includes: sr.includes,
	}
	for k, v := range sr.defines {
		r.Defines = append(r.Defines, &pb.DefineEntry{
			MacroName:   k,
			MacroValues: v,
		})
	}
	data, err := proto.Marshal(r)
	if err != nil {
		return err
	}
	c.eg.Go(func() error {
		return c.db.Batch(func(tx *bbolt.Tx) error {
			b := tx.Bucket([]byte(bucketName))
			return b.Put([]byte(d.String()), data)
		})
	})
	return nil
}
