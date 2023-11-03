// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package request

import (
	requestpb "go.chromium.org/chromiumos/infra/proto/go/test_platform"
)

type (
	CTPRequests []*requestpb.Request
)
