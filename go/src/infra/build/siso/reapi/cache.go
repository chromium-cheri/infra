// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package reapi

import (
	"context"
	"fmt"
	"io"

	rpb "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	bpb "google.golang.org/genproto/googleapis/bytestream"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"infra/build/siso/o11y/trace"
	"infra/build/siso/reapi/retry"

	"infra/build/siso/o11y/clog"
	"infra/build/siso/reapi/bytestreamio"
	"infra/build/siso/reapi/digest"
)

// CacheStore provides a thin wrapper around REAPI client that gets and uploads blobs and action results.
type CacheStore struct {
	client *Client
}

func NewRemoteCache(c *Client) CacheStore {
	return CacheStore{client: c}
}

func (c CacheStore) String() string {
	return fmt.Sprintf("cachestore:reapi addr:%s instance:%s", c.client.opt.Address, c.client.opt.Instance)
}

// GetActionResult gets action result for the action identified by the digest.
func (c CacheStore) GetActionResult(ctx context.Context, d digest.Digest) (*rpb.ActionResult, error) {
	return c.client.GetActionResult(ctx, d)
}

// GetContent gets contents for the fname identified by the digest.
func (c CacheStore) GetContent(ctx context.Context, d digest.Digest, fname string) ([]byte, error) {
	return c.client.Get(ctx, d, fname)
}

// SetContent sets contents for the fname identified by the digest.
func (c CacheStore) SetContent(ctx context.Context, d digest.Digest, fname string, content []byte) error {
	data := digest.FromBytes(fname, content)
	if d != data.Digest() {
		return fmt.Errorf("digest mismatch: d=%s content=%s", d, data.Digest())
	}
	ds := digest.NewStore()
	ds.Set(data)
	_, err := c.client.UploadAll(ctx, ds)
	return err
}

func (c CacheStore) SetAllContent(ctx context.Context, ds *digest.Store) (int, error) {
	if c.client.conn == nil {
		return 0, status.Error(codes.FailedPrecondition, "conn is not configured")
	}
	ctx, span := trace.NewSpan(ctx, "upload-all")
	defer span.Close(nil)
	blobs := ds.List()
	span.SetAttr("blobs", len(blobs))
	var missings []digest.Digest
	// TODO(b/328332495): grpc should retry by service config?
	err := retry.Do(ctx, func() error {
		var err error
		missings, err = c.client.Missing(ctx, blobs)
		if err != nil {
			return fmt.Errorf("missings: %w", err)
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	clog.Infof(ctx, "upload %d -> missing %d", len(blobs), len(missings))
	span.SetAttr("missings", len(missings))
	var nuploads int
	// TODO(b/328332495): grpc should retry by service config?
	err = retry.Do(ctx, func() error {
		var err error
		nuploads, err = c.client.Upload(ctx, ds, missings)
		if err != nil {
			return fmt.Errorf("upload: %w", err)
		}
		return nil
	})
	return nuploads, err
}

// HasContent returns whether digest is in cache store.
func (c CacheStore) HasContent(ctx context.Context, d digest.Digest) bool {
	missing, err := c.client.Missing(ctx, []digest.Digest{d})
	if err != nil {
		clog.Warningf(ctx, "failed to call missing [%s]: %v", d, err)
		return false
	}
	return len(missing) != 1
}

// Source returns digest source for fname identified by the digest.
func (c CacheStore) Source(_ context.Context, d digest.Digest, fname string) digest.Source {
	return digestSource{
		c:     c.client,
		d:     d,
		fname: fname,
	}
}

type digestSourceReader struct {
	r io.ReadCloser
	n int
	c *Client
}

func (r *digestSourceReader) Read(buf []byte) (int, error) {
	n, err := r.r.Read(buf)
	r.n += n
	return n, err
}

func (r *digestSourceReader) Close() error {
	err := r.r.Close()
	r.c.m.ReadDone(r.n, err)
	return err
}

type digestSource struct {
	c     *Client
	d     digest.Digest
	fname string
}

func (s digestSource) Open(ctx context.Context) (io.ReadCloser, error) {
	r, err := bytestreamio.Open(ctx, bpb.NewByteStreamClient(s.c.conn), s.c.resourceName(s.d))
	if err != nil {
		s.c.m.ReadDone(0, err)
		return nil, err
	}
	rd, err := s.c.newDecoder(r, s.d)
	if err != nil {
		s.c.m.ReadDone(0, err)
		return nil, err
	}
	return &digestSourceReader{r: rd, c: s.c}, err
}

func (s digestSource) String() string {
	return fmt.Sprintf("digest-data-in-cas:%s for %s", s.d, s.fname)
}
