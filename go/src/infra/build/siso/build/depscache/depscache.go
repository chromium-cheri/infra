// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package depscache provides deps cache.
package depscache

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	log "github.com/golang/glog"
	"go.etcd.io/bbolt"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/proto"

	pb "infra/build/siso/build/depscache/proto"
	"infra/build/siso/o11y/clog"
)

const depsBucketName = "deps"
const fnamesBucketName = "fnames"
const lastAccessedBucketName = "lastAccessed"

// DepsCache is cache of deps.
type DepsCache struct {
	db *bbolt.DB

	fnameID sync.Map // fname -> int64
	idFname sync.Map // int64 -> fname
	nextID  atomic.Int64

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
	cache := &DepsCache{
		db: db,
	}
	err = db.Update(func(tx *bbolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte(depsBucketName))
		if err != nil {
			return err
		}
		b, err := tx.CreateBucketIfNotExists([]byte(fnamesBucketName))
		if err != nil {
			return err
		}
		err = b.ForEach(func(k, v []byte) error {
			fname := string(k)
			id, n := binary.Varint(v)
			if n < 0 || id == 0 {
				clog.Warningf(ctx, "invalid value for %s: %q id=%v", fname, v, id)
				return nil
			}
			cache.fnameID.Store(fname, id)
			cache.idFname.Store(id, fname)
			if log.V(1) {
				clog.Infof(ctx, "depscache fname=%s : %d", fname, id)
			}
			if id >= cache.nextID.Load() {
				cache.nextID.Store(id)
			}
			return nil
		})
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
		b := tx.Bucket([]byte(depsBucketName))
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
	inputs := make([]string, 0, len(r.Inputs))
	for _, in := range r.Inputs {
		v, ok := c.idFname.Load(in)
		if !ok {
			return nil, fmt.Errorf("missing fname id=%d", in)
		}
		inputs = append(inputs, v.(string))
	}
	return inputs, nil
}

// Put puts deps inputs for key.
func (c *DepsCache) Put(ctx context.Context, key []byte, inputs []string) error {
	if c == nil || c.db == nil {
		return nil
	}
	fnames := make(map[string]int64)
	r := &pb.Deps{}
	for _, in := range inputs {
		var id int64
		v, loaded := c.fnameID.LoadOrStore(in, int64(0))
		if !loaded {
			id = c.nextID.Add(1)
			c.fnameID.Store(in, id)
			c.idFname.Store(id, in)
			fnames[in] = id
			if log.V(1) {
				clog.Infof(ctx, "depscache fname=%s id=%d", in, id)
			}
		} else {
			id = v.(int64)
		}
		for id == 0 {
			v, ok := c.fnameID.Load(in)
			if !ok {
				return fmt.Errorf("race in depscache.Put in=%s", in)
			}
			id = v.(int64)
		}
		r.Inputs = append(r.Inputs, id)
	}
	data, err := proto.Marshal(r)
	if err != nil {
		return err
	}
	ts := time.Now()
	c.eg.Go(func() error {
		return c.db.Batch(func(tx *bbolt.Tx) error {
			b := tx.Bucket([]byte(depsBucketName))
			err := b.Put(key, data)
			if err != nil {
				return err
			}
			b = tx.Bucket([]byte(fnamesBucketName))
			for k, v := range fnames {
				key := []byte(k)
				buf := make([]byte, binary.MaxVarintLen64)
				n := binary.PutVarint(buf, v)
				err := b.Put([]byte(key), buf[:n])
				if err != nil {
					return err
				}
			}
			b = tx.Bucket([]byte(lastAccessedBucketName))
			buf := make([]byte, binary.MaxVarintLen64)
			n := binary.PutVarint(buf, ts.UnixNano())
			return b.Put(key, buf[:n])
		})
	})
	return nil
}
