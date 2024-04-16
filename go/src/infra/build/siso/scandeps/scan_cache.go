// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scandeps

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"google.golang.org/protobuf/proto"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/reapi/digest"
	pb "infra/build/siso/scandeps/proto"
)

type Cache struct {
	dir string

	// TODO: iometrics
}

// NewCache returns a scanResults cache.
func NewCache(ctx context.Context, dir string) (*Cache, error) {
	// TODO: garbage collect?
	cache := &Cache{
		dir: dir,
	}
	return cache, nil
}

// Close closes the cache.
func (c *Cache) Close(ctx context.Context) error {
	// TODO: garbage collect?
	return nil
}

func (c *Cache) cacheFilename(d digest.Digest) string {
	return filepath.Join(c.dir, d.Hash[:2], fmt.Sprintf("%s-%d", d.Hash[2:], d.SizeBytes), "scan_results.pbz")
}

func (c *Cache) scanResult(ctx context.Context, d digest.Digest) (*scanResult, error) {
	if c == nil || c.dir == "" {
		return nil, errors.New("no scan cache")
	}
	fname := c.cacheFilename(d)
	buf, err := os.ReadFile(fname)
	if err != nil {
		return nil, err
	}
	gr, err := gzip.NewReader(bytes.NewReader(buf))
	if err != nil {
		rerr := os.Remove(fname)
		clog.Warningf(ctx, "corrupt %s: %v -> removing %v", fname, err, rerr)
		return nil, err
	}
	defer gr.Close()
	buf, err = io.ReadAll(gr)
	if err != nil {
		rerr := os.Remove(fname)
		clog.Warningf(ctx, "corrupt %s: %v -> removing %v", fname, err, rerr)
		return nil, err
	}
	r := &pb.ScanResult{}
	err = json.Unmarshal(buf, &r)
	if err != nil {
		rerr := os.Remove(fname)
		clog.Warningf(ctx, "corrupt %s: %v -> removing %v", fname, err, rerr)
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
	if c == nil || c.dir == "" {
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
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	_, err = gw.Write(data)
	if err != nil {
		return err
	}
	err = gw.Close()
	if err != nil {
		return err
	}
	fname := c.cacheFilename(d)
	err = os.MkdirAll(filepath.Dir(fname), 0755)
	if err != nil {
		return err
	}
	return os.WriteFile(fname, buf.Bytes(), 0644)
}
