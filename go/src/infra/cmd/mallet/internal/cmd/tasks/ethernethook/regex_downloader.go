// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ethernethook

import (
	"context"
	"regexp"

	"cloud.google.com/go/storage"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/api/iterator"
)

func NewRegexDownloader(bucket string, query *storage.Query, patterns []string) (*RegexDownloader, error) {
	var out RegexDownloader
	out.Bucket = bucket
	out.Query = query
	var mErr errors.MultiError
	for _, pattern := range patterns {
		r, cErr := regexp.Compile(pattern)
		if cErr != nil {
			mErr = append(mErr, cErr)
			continue
		}
		out.Patterns = append(out.Patterns, r)
	}
	if len(mErr) > 0 {
		return nil, mErr
	}
	return &out, nil
}

type RegexDownloader struct {
	Bucket    string
	Query     *storage.Query
	Patterns  []*regexp.Regexp
	Attrs     []*storage.ObjectAttrs
	ScanLimit int
}

func (d RegexDownloader) GetScanLimit() int {
	if d.ScanLimit <= 0 {
		return 10000
	}
	return d.ScanLimit
}

func (d *RegexDownloader) FindPaths(ctx context.Context, e *extendedGSClient) error {
	var state LsState
	it := e.Ls(ctx, d.Bucket, d.Query)
	tally := 0
	for it(&state) {
		if tally > d.GetScanLimit() {
			return errors.Reason("scan limit %d exceeded", d.GetScanLimit()).Err()
		}
		tally++
		name := e.ExpandName(d.Bucket, state.Attrs)
		for _, pattern := range d.Patterns {
			if pattern.MatchString(name) {
				d.Attrs = append(d.Attrs, state.Attrs)
			}
		}
	}
	if state.Err == nil || errors.Is(state.Err, iterator.Done) {
		return nil
	}
	return errors.Annotate(state.Err, "regex downloader find paths").Err()
}
