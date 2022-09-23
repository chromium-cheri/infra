// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ethernethook

import (
	"context"
	"fmt"

	"cloud.google.com/go/storage"
)

type RegexDownloader struct {
	Bucket   string
	Query    *storage.Query
	Patterns []string
}

func (d *RegexDownloader) GetFiles(ctx context.Context, e *extendedGSClient) ([]*storage.ObjectAttrs, error) {
	return nil, fmt.Errorf("not yet implemented")
}
