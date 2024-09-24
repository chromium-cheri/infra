// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"log"

	"go.chromium.org/chromiumos/config/go/test/api"
)

func GenerateDynamicUpdates(req *api.InternalTestplan, updater *ANTSPublishUpdater, log *log.Logger) error {
	//  no-op for now.
	return nil
}
