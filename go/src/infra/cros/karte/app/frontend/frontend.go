// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"time"

	"github.com/golang/protobuf/ptypes"

	"infra/cros/karte/app/config"
)

// defaultTimeout has a default duration of one hour.
var defaultTimeout time.Duration = 60

// get the default timeout
func getHandlerTimeout(ctx context.Context) time.Duration {
	config := config.Get(ctx)

	dur, err := ptypes.Duration(config.Karte.HandlerTimeout)
	if err != nil {
		return defaultTimeout
	}
	return dur
}
