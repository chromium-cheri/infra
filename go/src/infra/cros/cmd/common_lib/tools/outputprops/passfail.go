// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package outputprops sets up the infrastructure to write custom types to the
// LUCIEXE output properties.
package outputprops

import (
	ctppb "go.chromium.org/chromiumos/infra/proto/go/test_platform/v2"
	"go.chromium.org/luci/luciexe/build"
)

// The luciexe/build API will handle the actual definition of these functions.
// We just need to define a function pointer to pass in.

var CTPv2PassFail = build.RegisterOutputProperty[*ctppb.SummaryMap]("$ctpv2/passFail")
