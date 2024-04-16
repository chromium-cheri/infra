// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scandeps

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	_ "modernc.org/sqlite"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/reapi/digest"
)

//go:embed cache.schema
var cacheSchema string

type Cache struct {
	db *sql.DB

	q    chan cacheReq
	done chan struct{}
}

// NewCache returns a scanResults cache.
func NewCache(ctx context.Context, dbName string) (*Cache, error) {
	db, err := sql.Open("sqlite", dbName)
	if err != nil {
		return nil, err
	}
	_, err = db.ExecContext(ctx, `
PRAGMA journal_mode = WAL;
`)
	if err != nil {
		return nil, err
	}
	row := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM scanResults;`)
	var n int
	err = row.Scan(&n)
	if err != nil {
		_, eerr := db.ExecContext(ctx, cacheSchema)
		if eerr != nil {
			clog.Warningf(ctx, "failed to initialize cache: %v", eerr)
			cerr := db.Close()
			if cerr != nil {
				clog.Warningf(ctx, "failed to close cache db: %v", cerr)
			}
			rerr := os.Remove(dbName)
			if rerr != nil {
				clog.Warningf(ctx, "failed to remove corrupted cache db: %v", rerr)
			}
			return nil, fmt.Errorf("failed to open cache db: %v", err)
		}
	}
	// TODO: garbage collect?

	cache := &Cache{
		db:   db,
		q:    make(chan cacheReq, 20000),
		done: make(chan struct{}),
	}
	go cache.run(ctx)
	return cache, nil
}

// Close closes the db for the cache.
func (c *Cache) Close(ctx context.Context) error {
	if c == nil || c.db == nil {
		return nil
	}
	close(c.q)
	clog.Infof(ctx, "stop scan cache: pending=%d", len(c.q))
	<-c.done
	return c.db.Close()
}

type cacheReq struct {
	d digest.Digest

	includes []string
	defines  map[string][]string
}

func (c *Cache) run(ctx context.Context) {
	// single writer to avoid SQLITE_BUSY (database is locked) error
	defer close(c.done)
	for {
		select {
		case <-ctx.Done():
			return
		case req, ok := <-c.q:
			if !ok {
				return
			}
			if len(req.includes) == 0 && len(req.defines) == 0 {
				// just update timestamp.
				_, err := c.db.ExecContext(ctx, `UPDATE scanResults SET timestamp = ? WHERE digest = ?;`, time.Now().Unix(), req.d.String())
				if err != nil {
					clog.Warningf(ctx, "failed to update timestamp of scanResults for %v: %v", req.d, err)
				}
				continue
			}
			incs, err := json.Marshal(req.includes)
			if err != nil {
				clog.Warningf(ctx, "failed to marshal includes %q: %v", req.includes, err)
				continue
			}
			defs, err := json.Marshal(req.defines)
			if err != nil {
				clog.Warningf(ctx, "failed to marshal defines %q: %v", req.defines, err)
				continue
			}
			_, err = c.db.ExecContext(ctx, `INSERT INTO scanResults (digest, includes, defines, timestamp) VALUES (?, ?, ?, ?);`, req.d.String(), string(incs), string(defs), time.Now().Unix())
			if err != nil {
				clog.Warningf(ctx, "failed to insert scanResult for %s: %v", req.d, err)
				continue
			}
		}
	}
}

func (c *Cache) scanResult(ctx context.Context, d digest.Digest) (*scanResult, error) {
	if c == nil || c.db == nil {
		return nil, errors.New("no scandb")
	}
	// transaction causes SQLITE_BUSY in setScanResult?
	row := c.db.QueryRowContext(ctx, `SELECT includes, defines FROM scanResults WHERE digest = ?;`, d.String())
	var incs, defs string
	err := row.Scan(&incs, defs)
	if err != nil {
		return nil, err
	}
	sr := &scanResult{}
	err = json.Unmarshal([]byte(incs), &sr.includes)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal includes %q: %w", incs, err)
	}
	err = json.Unmarshal([]byte(defs), &sr.defines)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal defines %q: %w", defs, err)
	}
	c.q <- cacheReq{
		d: d,
	}
	return sr, nil
}

func (c *Cache) setScanResult(ctx context.Context, d digest.Digest, sr *scanResult) error {
	if c == nil || c.db == nil {
		return nil
	}
	c.q <- cacheReq{
		d:        d,
		includes: sr.includes,
		defines:  sr.defines,
	}
	return nil
}
