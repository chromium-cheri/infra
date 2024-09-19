// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package outputprops sets up the infrastructure to write custom types to the
// LUCIEXE output properties.
package outputprops

import (
	"context"

	ctppb "go.chromium.org/chromiumos/infra/proto/go/test_platform/v2"
	"go.chromium.org/luci/luciexe/build"
)

// The luciexe/build API will handle the actual definition of these functions.
// We just need to define a function pointer to pass in.

var CTPv2PassFailWriter func(context.Context, *ctppb.SummaryMap)
var CTPv2PassFailMerger func(context.Context, *ctppb.SummaryMap)

// InitCTPv2PassFailNamespace sets the namespace for the custom defined output
// props.
// NOTE: This must be done before the build starts and also cannot be called
// twice.
func InitCTPv2PassFailNamespace() {
	build.MakePropertyModifier("$ctpv2/passFail", &CTPv2PassFailWriter, &CTPv2PassFailMerger)
}
