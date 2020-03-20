// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"time"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

// Name of the per-entry metadata file.
const metadataFile = "cache.json"

// cacheMetadata exists as `cache.json` file in the directory dedicated to some
// unpacked tarball.
type cacheMetadata struct {
	Created time.Time `json:"created"` // when it was created
	Touched time.Time `json:"touched"` // when it was touched the last time
}

// modifyMetadata reads `cache.json` (if exists), calls the callback to update
// it, and stores the result.
func modifyMetadata(ctx context.Context, dir string, cb func(m *cacheMetadata)) error {
	path := filepath.Join(dir, metadataFile)

	blob, err := ioutil.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return errors.Annotate(err, "failed to read the existing metadata file").Err()
	}

	m := cacheMetadata{}
	if len(blob) != 0 {
		if err := json.Unmarshal(blob, &m); err != nil {
			logging.Warningf(ctx, "Ignoring bad metadata file at %q (%s)", path, err)
			m = cacheMetadata{}
		}
	}

	cb(&m)

	if blob, err = json.MarshalIndent(&m, "", "  "); err != nil {
		return errors.Annotate(err, "failed to marshal metadata").Err()
	}
	if err := ioutil.WriteFile(path, blob, 0600); err != nil {
		return errors.Annotate(err, "failed to write the metadata file").Err()
	}

	return nil
}
