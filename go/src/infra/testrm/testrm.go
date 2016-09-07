// Copyright 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testrm

import (
	"os"

	"github.com/luci/luci-go/common/logging"
	"golang.org/x/net/context"
)

func rmrec(ctx context.Context, path string) error {
	logging.Debugf(ctx, "Deleting %s", path)
	return os.RemoveAll(path)
}
